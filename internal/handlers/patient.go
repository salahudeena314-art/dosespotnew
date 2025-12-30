package handlers

import (
	"dosespot-api/internal/client"

	"github.com/gin-gonic/gin"
)

// PatientHandler handles patient-related requests
type PatientHandler struct {
	client *client.DoseSpotClient
}

// NewPatientHandler creates a new patient handler
func NewPatientHandler(client *client.DoseSpotClient) *PatientHandler {
	return &PatientHandler{
		client: client,
	}
}

// CreatePatient handles POST /dosespot/patients
func (h *PatientHandler) CreatePatient(c *gin.Context) {
	// Parse JSON body (validates JSON format but no business rules)
	var jsonBody interface{}
	if err := c.ShouldBindJSON(&jsonBody); err != nil {
		c.JSON(400, gin.H{"error": "invalid JSON body"})
		return
	}

	// Forward request to DoseSpot API
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "POST", "/api/patients", jsonBody)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

