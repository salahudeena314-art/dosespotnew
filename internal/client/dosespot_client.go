package client

import (
	"net/http"
)

// DoseSpotClient is a client for interacting with the DoseSpot API
type DoseSpotClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewDoseSpotClient creates a new DoseSpot client instance
func NewDoseSpotClient(baseURL string) *DoseSpotClient {
	return &DoseSpotClient{
		httpClient: &http.Client{},
		baseURL:    baseURL,
	}
}

// This is a placeholder implementation
// Actual DoseSpot API integration will be added later

