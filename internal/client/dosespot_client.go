package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// DoseSpotClient is a client for interacting with the DoseSpot API
type DoseSpotClient struct {
	httpClient    *http.Client
	baseURL       string
	subscriptionKey string
}

// NewDoseSpotClient creates a new DoseSpot client instance
func NewDoseSpotClient(baseURL, subscriptionKey string) *DoseSpotClient {
	return &DoseSpotClient{
		httpClient:     &http.Client{},
		baseURL:        baseURL,
		subscriptionKey: subscriptionKey,
	}
}

// Do performs an HTTP request to the DoseSpot API
// Returns the response body as bytes, status code, and any error
func (c *DoseSpotClient) Do(ctx context.Context, method, requestPath string, body interface{}) ([]byte, int, error) {
	// Build the full URL
	baseURL, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid base URL: %w", err)
	}

	// Join the base URL with the request path
	// Ensure request path starts with / for proper resolution
	if !strings.HasPrefix(requestPath, "/") {
		requestPath = "/" + requestPath
	}
	relativeURL, err := url.Parse(requestPath)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid request path: %w", err)
	}
	fullURL := baseURL.ResolveReference(relativeURL).String()

	// Prepare request body
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Subscription-Key", c.subscriptionKey)
	req.Header.Set("Authorization", "Bearer mock-token")

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response body: %w", err)
	}

	return respBody, resp.StatusCode, nil
}

