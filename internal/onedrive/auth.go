package onedrive

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/go-resty/resty/v2"
)

// AuthURL builds the Microsoft OAuth 2.0 authorization URL.
// tenant can be "common", "organizations", or a specific tenant ID.
func AuthURL(clientID, redirectURI, region string) string {
	host, ok := onedriveHostMap[region]
	if !ok {
		host = onedriveHostMap["global"]
	}

	return fmt.Sprintf(
		"%s/common/oauth2/v2.0/authorize?client_id=%s&response_type=code&redirect_uri=%s&scope=%s&response_mode=query",
		host.Oauth,
		clientID,
		url.QueryEscape(redirectURI),
		url.QueryEscape("offline_access Files.ReadWrite.All"),
	)
}

// ExchangeCode exchanges an OAuth authorization code for tokens.
func ExchangeCode(clientID, clientSecret, redirectURI, code, region string) (*TokenResponse, error) {
	host, ok := onedriveHostMap[region]
	if !ok {
		host = onedriveHostMap["global"]
	}

	tokenURL := fmt.Sprintf("%s/common/oauth2/v2.0/token", host.Oauth)

	var resp TokenResponse
	var errResp TokenError

	_, err := resty.New().R().
		SetResult(&resp).
		SetError(&errResp).
		SetFormData(map[string]string{
			"grant_type":    "authorization_code",
			"client_id":     clientID,
			"client_secret": clientSecret,
			"code":          code,
			"redirect_uri":  redirectURI,
		}).
		Post(tokenURL)

	if err != nil {
		return nil, fmt.Errorf("token exchange request failed: %w", err)
	}

	if errResp.Error != "" {
		return nil, fmt.Errorf("token exchange error: %s - %s", errResp.Error, errResp.ErrorDescription)
	}

	if resp.AccessToken == "" {
		return nil, fmt.Errorf("empty access token in response")
	}

	return &resp, nil
}

// RefreshAccessToken refreshes the access token using a refresh token.
func RefreshAccessToken(clientID, clientSecret, redirectURI, refreshToken, region string) (*TokenResponse, error) {
	return RefreshAccessTokenWithProxy(clientID, clientSecret, redirectURI, refreshToken, region, "", "")
}

// RefreshAccessTokenWithProxy refreshes the access token. If apiURL is set, it uses
// the proxy API (e.g. OpenList renewapi) instead of calling Microsoft directly.
func RefreshAccessTokenWithProxy(clientID, clientSecret, redirectURI, refreshToken, region, apiURL, apiToken string) (*TokenResponse, error) {
	// Proxy mode: use the external API for token refresh
	if apiURL != "" {
		return refreshTokenViaProxy(apiURL, refreshToken, apiToken)
	}

	// Direct mode: call Microsoft's token endpoint
	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("client ID and client secret are required for token refresh")
	}

	host, ok := onedriveHostMap[region]
	if !ok {
		host = onedriveHostMap["global"]
	}

	tokenURL := fmt.Sprintf("%s/common/oauth2/v2.0/token", host.Oauth)

	var resp TokenResponse
	var errResp TokenError

	_, err := resty.New().R().
		SetResult(&resp).
		SetError(&errResp).
		SetFormData(map[string]string{
			"grant_type":    "refresh_token",
			"client_id":     clientID,
			"client_secret": clientSecret,
			"redirect_uri":  redirectURI,
			"refresh_token": refreshToken,
		}).
		Post(tokenURL)

	if err != nil {
		return nil, fmt.Errorf("token refresh request failed: %w", err)
	}

	if errResp.Error != "" {
		return nil, fmt.Errorf("token refresh error: %s - %s", errResp.Error, errResp.ErrorDescription)
	}

	if resp.AccessToken == "" {
		return nil, fmt.Errorf("empty access token in response")
	}

	return &resp, nil
}

// refreshTokenViaProxy calls an external API to refresh the token.
// Primary format: OpenList-style GET with query params + Bearer auth
//   GET {apiURL}?refresh_ui={token}&server_use=true&driver_txt=onedrive_pr
//   Authorization: Bearer {apiToken}
//   Response: {"refresh_token":"...", "access_token":"...", "text":"error if any"}
// Falls back to POST-based formats for compatibility with other proxy services.
func refreshTokenViaProxy(apiURL, refreshToken, apiToken string) (*TokenResponse, error) {
	// Format 1: OpenList-style GET with query params + Bearer auth
	var resp struct {
		RefreshToken string `json:"refresh_token"`
		AccessToken  string `json:"access_token"`
		ErrorMessage string `json:"text"`
	}
	getReq := resty.New().
		SetTimeout(30 * time.Second).
		R().
		SetResult(&resp).
		SetQueryParams(map[string]string{
			"refresh_ui": refreshToken,
			"server_use": "true",
			"driver_txt": "onedrive_pr",
		})

	// Add API token as Bearer auth if provided
	if apiToken != "" {
		getReq.SetHeader("Authorization", "Bearer "+apiToken)
	}

	getResp, err := getReq.Get(apiURL)

	if err != nil {
		// Network error, try POST fallback
		goto fallbackPost
	}

	if getResp.StatusCode() != 200 {
		goto fallbackPost
	}

	if resp.RefreshToken != "" && resp.AccessToken != "" {
		return &TokenResponse{
			RefreshToken: resp.RefreshToken,
			AccessToken:  resp.AccessToken,
		}, nil
	}

	if resp.ErrorMessage != "" {
		return nil, fmt.Errorf("proxy token refresh error: %s", resp.ErrorMessage)
	}

fallbackPost:
	// Fallback: try POST with JSON body + Bearer auth (generic proxy format)
	body := map[string]string{"refresh_token": refreshToken}
	bodyBytes, _ := json.Marshal(body)

	postReq := resty.New().R().
		SetHeader("Content-Type", "application/json").
		SetBody(bodyBytes)
	if apiToken != "" {
		postReq.SetHeader("Authorization", "Bearer "+apiToken)
	}

	resp2, postErr := postReq.Post(apiURL)

	if postErr != nil {
		return nil, fmt.Errorf("proxy token refresh failed: GET and POST requests both failed (last error: %w)", postErr)
	}

	if resp2 == nil {
		return nil, fmt.Errorf("proxy token refresh failed: empty response from proxy API")
	}

	if resp2.StatusCode() != 200 {
		return nil, fmt.Errorf("proxy token refresh failed: HTTP %d  --  %s", resp2.StatusCode(), string(resp2.Body()))
	}

	// Try wrapped response: {"code":200,"data":{...}}
	var wrapped struct {
		Code int            `json:"code"`
		Data *TokenResponse `json:"data"`
	}
	if err := json.Unmarshal(resp2.Body(), &wrapped); err == nil && wrapped.Data != nil && wrapped.Data.AccessToken != "" {
		return wrapped.Data, nil
	}

	// Try plain TokenResponse
	var tok TokenResponse
	if err := json.Unmarshal(resp2.Body(), &tok); err == nil && tok.AccessToken != "" {
		return &tok, nil
	}

	// Neither format matched  --  include the response body in the error
	return nil, fmt.Errorf("failed to refresh token via proxy: unexpected response format (status=%d, body=%s)", resp2.StatusCode(), string(resp2.Body()))
}
