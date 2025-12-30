package handlers

import (
	"dosespot-api/internal/client"
	"fmt"

	"github.com/gin-gonic/gin"
)

// PrescriptionHandler handles prescription-related requests
type PrescriptionHandler struct {
	client *client.DoseSpotClient
}

// NewPrescriptionHandler creates a new prescription handler
func NewPrescriptionHandler(client *client.DoseSpotClient) *PrescriptionHandler {
	return &PrescriptionHandler{
		client: client,
	}
}

// CreatePrescription handles POST /dosespot/prescriptions
func (h *PrescriptionHandler) CreatePrescription(c *gin.Context) {
	// Get patientId from query parameters
	patientId := c.Query("patientId")
	if patientId == "" {
		c.JSON(400, gin.H{"error": "patientId query parameter is required"})
		return
	}

	// Parse JSON body (validates JSON format but no business rules)
	var jsonBody interface{}
	if err := c.ShouldBindJSON(&jsonBody); err != nil {
		c.JSON(400, gin.H{"error": "invalid JSON body"})
		return
	}

	// Build path with patientId
	requestPath := fmt.Sprintf("/api/patients/%s/prescriptions/coded", patientId)

	// Forward request to DoseSpot API
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "POST", requestPath, jsonBody)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

