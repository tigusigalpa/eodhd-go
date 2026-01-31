package eodhd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	// BaseURL is the base URL for the EODHD API
	BaseURL = "https://eodhd.com/api"
)

// Client is the main client for the EODHD API.
// It handles authentication and HTTP requests to the EODHD API endpoints.
type Client struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

// NewClient creates a new EODHD API client with the provided API key.
// The client uses a default HTTP client with a 30-second timeout.
//
// Example:
//
//	client := eodhd.NewClient("your-api-key-here")
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL: BaseURL,
	}
}

// NewClientWithHTTPClient creates a new EODHD API client with a custom HTTP client.
// This allows you to configure timeouts, proxies, and other HTTP client settings.
//
// Example:
//
//	httpClient := &http.Client{
//		Timeout: 60 * time.Second,
//	}
//	client := eodhd.NewClientWithHTTPClient("your-api-key", httpClient)
func NewClientWithHTTPClient(apiKey string, httpClient *http.Client) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: httpClient,
		baseURL:    BaseURL,
	}
}

// SetBaseURL sets a custom base URL for the API.
// This is useful for testing or using alternative endpoints.
func (c *Client) SetBaseURL(baseURL string) {
	c.baseURL = baseURL
}

// buildURL constructs the full API URL with the endpoint and query parameters.
func (c *Client) buildURL(endpoint string, params map[string]string) string {
	u, _ := url.Parse(c.baseURL + endpoint)
	q := u.Query()

	q.Set("api_token", c.apiKey)
	q.Set("fmt", "json")

	for key, value := range params {
		if value != "" {
			q.Set(key, value)
		}
	}

	u.RawQuery = q.Encode()
	return u.String()
}

// get performs a GET request to the specified endpoint with the given parameters.
func (c *Client) get(endpoint string, params map[string]string) ([]byte, error) {
	fullURL := c.buildURL(endpoint, params)

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiError APIError
		if err := json.Unmarshal(body, &apiError); err == nil && apiError.Message != "" {
			return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, apiError.Message)
		}
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// unmarshalResponse unmarshals the JSON response into the provided interface.
func (c *Client) unmarshalResponse(data []byte, v interface{}) error {
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}
	return nil
}

// APIError represents an error response from the EODHD API.
type APIError struct {
	Message string                 `json:"message"`
	Errors  map[string]interface{} `json:"errors"`
}
