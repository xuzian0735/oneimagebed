package onedrive

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// ProgressFunc is a callback for upload progress (0-100).
type ProgressFunc func(percent float64)

// UploadSmall uploads a file <= 4MB using a simple PUT request.
func (c *Client) UploadSmall(ctx context.Context, filePath string, reader io.Reader, size int64, mimeType string) (*DriveItem, error) {
	body, err := reusableSmallUploadBody(reader)
	if err != nil {
		return nil, err
	}
	return c.uploadSmallWithRetry(ctx, filePath, body, size, mimeType, false)
}

func (c *Client) uploadSmallWithRetry(ctx context.Context, filePath string, reader io.ReadSeeker, size int64, mimeType string, tokenRefreshed bool) (*DriveItem, error) {
	url := fmt.Sprintf("%s/v1.0/me/drive/root:%s:/content", c.apiBase, filePath)

	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("failed to rewind upload body: %w", err)
	}

	req := c.httpClient.R().SetContext(ctx)
	if c.accessToken != "" {
		req.SetHeader("Authorization", "Bearer "+c.accessToken)
	}
	req.SetHeader("Content-Type", mimeType)
	req.SetBody(reader)
	req.SetContentLength(true)

	var graphErr GraphError
	req.SetError(&graphErr)

	resp, err := req.Put(url)
	if err != nil {
		return nil, fmt.Errorf("small upload failed: %w", err)
	}

	if graphErr.Error.Code != "" {
		if graphErr.Error.Code == "InvalidAuthenticationToken" && !tokenRefreshed {
			tokenResp, err := RefreshAccessTokenWithProxy(c.clientID, c.clientSecret, c.redirectURI, c.refreshToken, c.region, c.apiURL, c.apiToken)
			if err != nil {
				return nil, err
			}
			c.accessToken = tokenResp.AccessToken
			if tokenResp.RefreshToken != "" {
				c.refreshToken = tokenResp.RefreshToken
			}
			return c.uploadSmallWithRetry(ctx, filePath, reader, size, mimeType, true)
		}
		return nil, fmt.Errorf("small upload graph error: %s - %s", graphErr.Error.Code, graphErr.Error.Message)
	}

	_ = resp

	// Fetch the created item for metadata
	return c.GetFile(ctx, filePath)
}

func reusableSmallUploadBody(reader io.Reader) (io.ReadSeeker, error) {
	if seeker, ok := reader.(io.ReadSeeker); ok {
		return seeker, nil
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read small upload body: %w", err)
	}
	return bytes.NewReader(data), nil
}

// UploadLarge uploads a file > 4MB using chunked upload session.
func (c *Client) UploadLarge(ctx context.Context, filePath string, reader io.ReadSeeker, size int64, mimeType string, chunkSizeMB int64, progress ProgressFunc) (*DriveItem, error) {
	// Step 1: Create upload session
	sessionURL := fmt.Sprintf("%s/v1.0/me/drive/root:%s:/createUploadSession", c.apiBase, filePath)

	sessionBody := map[string]interface{}{
		"item": map[string]interface{}{
			"@microsoft.graph.conflictBehavior": "rename",
			"fileSystemInfo": map[string]interface{}{
				"lastModifiedDateTime": time.Now().UTC().Format(time.RFC3339),
			},
		},
	}

	bodyBytes, _ := json.Marshal(sessionBody)

	var sessionResp map[string]interface{}
	err := c.Request(ctx, http.MethodPost, sessionURL, nil, &sessionResp)
	if err != nil {
		// Fallback to raw request if Request doesn't handle the response well
		respBytes, err := c.RawRequest(ctx, http.MethodPost, sessionURL, bodyBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to create upload session: %w", err)
		}
		if err := json.Unmarshal(respBytes, &sessionResp); err != nil {
			return nil, fmt.Errorf("failed to parse upload session response: %w", err)
		}
	}

	uploadURL, ok := sessionResp["uploadUrl"].(string)
	if !ok {
		return nil, fmt.Errorf("no uploadUrl in createUploadSession response")
	}

	// Step 2: Upload chunks
	chunkSize := chunkSizeMB * 1024 * 1024
	if chunkSize <= 0 {
		chunkSize = 5 * 1024 * 1024 // default 5MB
	}

	var uploaded int64 = 0

	for uploaded < size {
		// Check cancellation
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Calculate chunk bounds
		remaining := size - uploaded
		chunkLen := min(chunkSize, remaining)

		// Seek to chunk position
		if _, err := reader.Seek(uploaded, io.SeekStart); err != nil {
			return nil, fmt.Errorf("failed to seek to position %d: %w", uploaded, err)
		}

		// Read chunk
		chunkReader := io.LimitReader(reader, chunkLen)

		// Upload chunk with retries
		err := c.uploadChunk(ctx, uploadURL, chunkReader, uploaded, uploaded+chunkLen-1, size)
		if err != nil {
			return nil, fmt.Errorf("chunk upload failed at %d-%d: %w", uploaded, uploaded+chunkLen-1, err)
		}

		uploaded += chunkLen

		if progress != nil {
			progress(float64(uploaded) * 100 / float64(size))
		}
	}

	// Fetch the complete item
	return c.GetFile(ctx, filePath)
}

// uploadChunk uploads a single chunk with retry logic.
func (c *Client) uploadChunk(ctx context.Context, uploadURL string, reader io.Reader, start, end, total int64) error {
	chunkLen := end - start + 1

	for attempt := 0; attempt < 3; attempt++ {
		req := c.httpClient.R().SetContext(ctx)
		req.SetBody(reader)
		req.SetHeader("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, total))
		req.SetHeader("Content-Length", fmt.Sprintf("%d", chunkLen))

		resp, err := req.Put(uploadURL)
		if err != nil {
			if attempt == 2 {
				return fmt.Errorf("chunk request failed after 3 attempts: %w", err)
			}
			logrus.Debugf("Chunk upload attempt %d failed: %v, retrying...", attempt+1, err)
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}

		status := resp.StatusCode()
		switch {
		case status >= 500 && status <= 504:
			if attempt == 2 {
				return fmt.Errorf("server error %d after 3 attempts", status)
			}
			logrus.Debugf("Server error %d on attempt %d, retrying...", status, attempt+1)
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		case status == 200, status == 201, status == 202:
			return nil // success
		default:
			body, _ := io.ReadAll(resp.RawBody())
			return fmt.Errorf("unexpected status %d: %s", status, string(body))
		}
	}

	return fmt.Errorf("max retries exceeded")
}

// GetDirectUploadInfo creates an upload session and returns the info for direct client upload.
func (c *Client) GetDirectUploadInfo(ctx context.Context, filePath string) (*DirectUploadInfo, error) {
	sessionURL := fmt.Sprintf("%s/v1.0/me/drive/root:%s:/createUploadSession", c.apiBase, filePath)

	body := map[string]interface{}{
		"item": map[string]interface{}{
			"@microsoft.graph.conflictBehavior": "rename",
		},
	}

	bodyBytes, _ := json.Marshal(body)

	var sessionResp map[string]interface{}
	respBytes, err := c.RawRequest(ctx, http.MethodPost, sessionURL, bodyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create upload session: %w", err)
	}

	if err := json.Unmarshal(respBytes, &sessionResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	uploadURL, ok := sessionResp["uploadUrl"].(string)
	if !ok || uploadURL == "" {
		return nil, fmt.Errorf("no uploadUrl in response")
	}

	return &DirectUploadInfo{
		UploadURL: uploadURL,
		ChunkSize: 5 * 1024 * 1024, // 5MB default
		Method:    "PUT",
	}, nil
}

// DirectUploadInfo holds info for client-side direct upload.
type DirectUploadInfo struct {
	UploadURL string `json:"upload_url"`
	ChunkSize int64  `json:"chunk_size"`
	Method    string `json:"method"`
}

// UploadSmallWithRestClient uploads a small file using the resty client.
func (c *Client) UploadSmallWithRestClient(ctx context.Context, filePath string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s/v1.0/me/drive/root:%s:/content", c.apiBase, filePath)

	return c.RawRequest(ctx, http.MethodPut, url, body)
}
