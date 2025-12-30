package handlers

import (
	"dosespot-api/internal/client"

	"github.com/gin-gonic/gin"
)

// ProviderHandler handles provider-related requests
type ProviderHandler struct {
	client *client.DoseSpotClient
}

// NewProviderHandler creates a new provider handler
func NewProviderHandler(client *client.DoseSpotClient) *ProviderHandler {
	return &ProviderHandler{
		client: client,
	}
}

// CreateProvider handles POST /dosespot/providers
func (h *ProviderHandler) CreateProvider(c *gin.Context) {
	// Parse JSON body (validates JSON format but no business rules)
	var jsonBody interface{}
	if err := c.ShouldBindJSON(&jsonBody); err != nil {
		c.JSON(400, gin.H{"error": "invalid JSON body"})
		return
	}

	// Forward request to DoseSpot API
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "POST", "/api/clinicians", jsonBody)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

