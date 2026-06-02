package onedrive

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// GetFile retrieves a DriveItem by its path.
func (c *Client) GetFile(ctx context.Context, filePath string) (*DriveItem, error) {
	url := fmt.Sprintf("%s/v1.0/me/drive/root:%s:", c.apiBase, filePath)

	var item DriveItem
	if err := c.Request(ctx, http.MethodGet, url, nil, &item); err != nil {
		return nil, fmt.Errorf("get file failed: %w", err)
	}
	return &item, nil
}

// GetFileByID retrieves a DriveItem by its item ID.
func (c *Client) GetFileByID(ctx context.Context, itemID string) (*DriveItem, error) {
	url := fmt.Sprintf("%s/v1.0/me/drive/items/%s", c.apiBase, itemID)

	var item DriveItem
	if err := c.Request(ctx, http.MethodGet, url, nil, &item); err != nil {
		return nil, fmt.Errorf("get file by ID failed: %w", err)
	}
	return &item, nil
}

// ListFiles lists all items in a directory with pagination.
func (c *Client) ListFiles(ctx context.Context, dirPath string) ([]DriveItem, error) {
	var allItems []DriveItem

	var apiURL string
	if dirPath == "/" || dirPath == "" {
		apiURL = fmt.Sprintf("%s/v1.0/me/drive/root/children", c.apiBase)
	} else {
		// Remove trailing colon encoding from path if needed
		cleanPath := strings.TrimSuffix(dirPath, ":")
		apiURL = fmt.Sprintf("%s/v1.0/me/drive/root:%s:/children", c.apiBase, cleanPath)
	}

	// Use select/expand for efficient queries
	apiURL += "?$top=1000&$expand=thumbnails($select=medium)&$select=id,name,size,fileSystemInfo,@microsoft.graph.downloadUrl,file,parentReference"

	for apiURL != "" {
		var list DriveItemList
		if err := c.Request(ctx, http.MethodGet, apiURL, nil, &list); err != nil {
			return nil, fmt.Errorf("list files failed: %w", err)
		}
		allItems = append(allItems, list.Value...)
		apiURL = list.NextLink
	}

	return allItems, nil
}

// DeleteFile deletes a DriveItem by its item ID.
func (c *Client) DeleteFile(ctx context.Context, itemID string) error {
	url := fmt.Sprintf("%s/v1.0/me/drive/items/%s", c.apiBase, itemID)

	err := c.Request(ctx, http.MethodDelete, url, nil, nil)
	if err != nil {
		return fmt.Errorf("delete file failed: %w", err)
	}
	return nil
}

// CreateFolder creates a new folder in OneDrive.
func (c *Client) CreateFolder(ctx context.Context, parentPath, folderName string) (*DriveItem, error) {
	var url string
	if parentPath == "/" || parentPath == "" {
		url = fmt.Sprintf("%s/v1.0/me/drive/root/children", c.apiBase)
	} else {
		url = fmt.Sprintf("%s/v1.0/me/drive/root:%s:/children", c.apiBase, parentPath)
	}

	body := map[string]interface{}{
		"name": folderName,
		"folder": map[string]interface{}{},
		"@microsoft.graph.conflictBehavior": "rename",
	}

	var item DriveItem
	if err := c.Request(ctx, http.MethodPost, url, body, &item); err != nil {
		return nil, fmt.Errorf("create folder failed: %w", err)
	}
	return &item, nil
}

// EnsureFolderPath ensures that a full folder path exists, creating folders as needed.
func (c *Client) EnsureFolderPath(ctx context.Context, path string) error {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	currentPath := ""

	for _, part := range parts {
		if part == "" {
			continue
		}
		currentPath += "/" + part

		_, err := c.GetFile(ctx, currentPath)
		if err != nil {
			// Folder doesn't exist, try to create it
			parentPath := strings.TrimSuffix(currentPath, "/"+part)
			if parentPath == "" {
				parentPath = "/"
			}
			if _, err := c.CreateFolder(ctx, parentPath, part); err != nil {
				return fmt.Errorf("failed to create folder %s: %w", part, err)
			}
		}
	}

	return nil
}

// GetThumbnailURL extracts the medium thumbnail URL from a DriveItem.
func GetThumbnailURL(item *DriveItem) string {
	if len(item.Thumbnails) > 0 {
		if item.Thumbnails[0].Medium.URL != "" {
			return item.Thumbnails[0].Medium.URL
		}
		if item.Thumbnails[0].Large.URL != "" {
			return item.Thumbnails[0].Large.URL
		}
		if item.Thumbnails[0].Small.URL != "" {
			return item.Thumbnails[0].Small.URL
		}
	}
	return ""
}

// GetDownloadURL gets a direct download URL for a file.
func (c *Client) GetDownloadURL(ctx context.Context, itemID string) (string, error) {
	item, err := c.GetFileByID(ctx, itemID)
	if err != nil {
		return "", err
	}
	if item.DownloadURL != "" {
		return item.DownloadURL, nil
	}
	return "", fmt.Errorf("no download URL available")
}

// CreateShareLink creates an anonymous shareable link for a file.
func (c *Client) CreateShareLink(ctx context.Context, itemID string) (string, error) {
	url := fmt.Sprintf("%s/v1.0/me/drive/items/%s/createLink", c.apiBase, itemID)

	body := CreateShareLinkBody{
		Type:  "view",
		Scope: "anonymous",
	}

	respBytes, err := c.RawRequest(ctx, http.MethodPost, url, body)
	if err != nil {
		return "", fmt.Errorf("create share link failed: %w", err)
	}

	var shareResp ShareLinkResponse
	if err := json.Unmarshal(respBytes, &shareResp); err != nil {
		return "", fmt.Errorf("failed to parse share link response: %w", err)
	}

	if shareResp.Link.WebURL != "" {
		return shareResp.Link.WebURL, nil
	}

	return "", fmt.Errorf("no web URL in share link response")
}

// GetDriveQuota retrieves OneDrive storage quota information.
func (c *Client) GetDriveQuota(ctx context.Context) (*DriveResponse, error) {
	url := fmt.Sprintf("%s/v1.0/me/drive", c.apiBase)

	var drive DriveResponse
	if err := c.Request(ctx, http.MethodGet, url, nil, &drive); err != nil {
		return nil, fmt.Errorf("get drive quota failed: %w", err)
	}
	return &drive, nil
}

// IsImageFile checks if the DriveItem is an image based on its MIME type.
func IsImageFile(item *DriveItem) bool {
	if item.File == nil {
		return false
	}
	mimeType := item.File.MimeType
	return strings.HasPrefix(mimeType, "image/")
}
