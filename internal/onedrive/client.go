package onedrive

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// Client wraps the Microsoft Graph API with automatic token refresh.
type Client struct {
	httpClient     *resty.Client
	accessToken    string
	clientID       string
	clientSecret   string
	redirectURI    string
	refreshToken   string
	region         string
	apiBase        string
	apiURL         string // proxy API URL for token refresh (e.g. OpenList renewapi)
	apiToken       string // API authentication token for proxy service
	onTokenRefresh TokenRefreshFunc
}

// TokenRefreshFunc is called after the client refreshes OAuth tokens.
type TokenRefreshFunc func(accessToken, refreshToken string) error

// ClientConfig holds the configuration for creating a Client.
type ClientConfig struct {
	ClientID       string
	ClientSecret   string
	RedirectURI    string
	RefreshToken   string
	Region         string // "global", "cn", "us", "de"
	ApiURL         string // optional proxy API URL for token refresh
	ApiToken       string // optional API auth token for proxy service
	OnTokenRefresh TokenRefreshFunc
}

// NewClient creates a new OneDrive API client.
func NewClient(cfg ClientConfig) *Client {
	host, ok := onedriveHostMap[cfg.Region]
	if !ok {
		host = onedriveHostMap["global"]
	}

	c := &Client{
		httpClient: resty.New().
			SetTimeout(60 * time.Second).
			SetRetryCount(2),
		accessToken:    "",
		clientID:       cfg.ClientID,
		clientSecret:   cfg.ClientSecret,
		redirectURI:    cfg.RedirectURI,
		refreshToken:   cfg.RefreshToken,
		region:         cfg.Region,
		apiBase:        host.Api,
		apiURL:         cfg.ApiURL,
		apiToken:       cfg.ApiToken,
		onTokenRefresh: cfg.OnTokenRefresh,
	}

	return c
}

// SetAccessToken sets the access token directly (useful after initial auth).
func (c *Client) SetAccessToken(token string) {
	c.accessToken = token
}

// GetRefreshToken returns the current refresh token (for persistence).
func (c *Client) GetRefreshToken() string {
	return c.refreshToken
}

func (c *Client) applyTokenResponse(tokenResp *TokenResponse) {
	if tokenResp == nil {
		return
	}

	c.accessToken = tokenResp.AccessToken
	if tokenResp.RefreshToken != "" {
		c.refreshToken = tokenResp.RefreshToken
	}

	if c.onTokenRefresh != nil {
		if err := c.onTokenRefresh(c.accessToken, c.refreshToken); err != nil {
			logrus.Warnf("Failed to persist refreshed OneDrive token: %v", err)
		}
	}
}

// Request sends an authenticated request to Microsoft Graph API.
// It automatically refreshes the token on 401 errors.
func (c *Client) Request(ctx context.Context, method, url string, body interface{}, result interface{}) error {
	return c.requestWithRetry(ctx, method, url, body, result, false)
}

func (c *Client) requestWithRetry(ctx context.Context, method, url string, body interface{}, result interface{}, tokenRefreshed bool) error {
	req := c.httpClient.R().SetContext(ctx)

	// Set auth header
	if c.accessToken != "" {
		req.SetHeader("Authorization", "Bearer "+c.accessToken)
	}

	// Set body if provided
	if body != nil {
		req.SetBody(body)
	}

	// Set result if provided
	var graphErr GraphError
	if result != nil {
		req.SetResult(result)
	}
	req.SetError(&graphErr)

	resp, err := req.Execute(method, url)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}

	// Check for Graph API errors
	if graphErr.Error.Code != "" {
		// Auto-refresh token on InvalidAuthenticationToken
		if graphErr.Error.Code == "InvalidAuthenticationToken" && !tokenRefreshed {
			logrus.Info("Access token expired, refreshing...")
			tokenResp, err := RefreshAccessTokenWithProxy(c.clientID, c.clientSecret, c.redirectURI, c.refreshToken, c.region, c.apiURL, c.apiToken)
			if err != nil {
				logrus.Errorf("Token refresh failed: %v", err)
				return fmt.Errorf("token refresh failed: %w", err)
			}
			c.applyTokenResponse(tokenResp)
			logrus.Info("Token refreshed successfully")
			return c.requestWithRetry(ctx, method, url, body, result, true)
		}
		return fmt.Errorf("graph API error: %s - %s", graphErr.Error.Code, graphErr.Error.Message)
	}

	// Copy response body to result if not already set by resty
	if result == nil {
		_ = resp
	}

	return nil
}

// RawRequest sends a raw HTTP request and returns the response bytes.
func (c *Client) RawRequest(ctx context.Context, method, url string, body interface{}) ([]byte, error) {
	return c.rawRequestWithRetry(ctx, method, url, body, false)
}

func (c *Client) rawRequestWithRetry(ctx context.Context, method, url string, body interface{}, tokenRefreshed bool) ([]byte, error) {
	req := c.httpClient.R().SetContext(ctx)

	if c.accessToken != "" {
		req.SetHeader("Authorization", "Bearer "+c.accessToken)
	}

	if body != nil {
		req.SetBody(body)
	}

	var graphErr GraphError
	req.SetError(&graphErr)

	resp, err := req.Execute(method, url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if graphErr.Error.Code != "" {
		if graphErr.Error.Code == "InvalidAuthenticationToken" && !tokenRefreshed {
			logrus.Info("Access token expired, refreshing...")
			tokenResp, err := RefreshAccessTokenWithProxy(c.clientID, c.clientSecret, c.redirectURI, c.refreshToken, c.region, c.apiURL, c.apiToken)
			if err != nil {
				logrus.Errorf("Token refresh failed: %v", err)
				return nil, fmt.Errorf("token refresh failed: %w", err)
			}
			c.applyTokenResponse(tokenResp)
			logrus.Info("Token refreshed successfully")
			return c.rawRequestWithRetry(ctx, method, url, body, true)
		}
		return nil, fmt.Errorf("graph API error: %s - %s", graphErr.Error.Code, graphErr.Error.Message)
	}

	return resp.Body(), nil
}

// GetAPIBase returns the Graph API base URL for the configured region.
func (c *Client) GetAPIBase() string {
	return c.apiBase
}

// GetRegion returns the configured region.
func (c *Client) GetRegion() string {
	return c.region
}

// ErrInvalidAuth is returned when the client needs re-authentication.
var ErrInvalidAuth = errors.New("invalid authentication, please re-authenticate with OneDrive")
