package handlers

import (
	"dosespot-api/internal/client"

	"github.com/gin-gonic/gin"
)

// ClinicHandler handles clinic-related requests
type ClinicHandler struct {
	client *client.DoseSpotClient
}

// NewClinicHandler creates a new clinic handler
func NewClinicHandler(client *client.DoseSpotClient) *ClinicHandler {
	return &ClinicHandler{
		client: client,
	}
}

// CreateClinic handles POST /dosespot/clinics
func (h *ClinicHandler) CreateClinic(c *gin.Context) {
	// Parse JSON body (validates JSON format but no business rules)
	var jsonBody interface{}
	if err := c.ShouldBindJSON(&jsonBody); err != nil {
		c.JSON(400, gin.H{"error": "invalid JSON body"})
		return
	}

	// Forward request to DoseSpot API
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "POST", "/api/clinics", jsonBody)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

