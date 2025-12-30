package handlers

import (
	"dosespot-api/internal/client"
	"fmt"
	"net/url"

	"github.com/gin-gonic/gin"
)

// MedicationHistoryHandler handles medication history-related requests
type MedicationHistoryHandler struct {
	client *client.DoseSpotClient
}

// NewMedicationHistoryHandler creates a new medication history handler
func NewMedicationHistoryHandler(client *client.DoseSpotClient) *MedicationHistoryHandler {
	return &MedicationHistoryHandler{
		client: client,
	}
}

// CreateConsent handles POST /dosespot/medication-history/consent
func (h *MedicationHistoryHandler) CreateConsent(c *gin.Context) {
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
	requestPath := fmt.Sprintf("/api/patients/%s/medications/history/consent", patientId)

	// Forward request to DoseSpot API
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "POST", requestPath, jsonBody)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

// GetMedicationHistory handles GET /dosespot/medication-history
func (h *MedicationHistoryHandler) GetMedicationHistory(c *gin.Context) {
	// Get patientId from query parameters
	patientId := c.Query("patientId")
	if patientId == "" {
		c.JSON(400, gin.H{"error": "patientId query parameter is required"})
		return
	}

	// Build path with patientId
	requestPath := fmt.Sprintf("/api/patients/%s/medications/history", patientId)

	// Get all query parameters and forward them (excluding patientId)
	queryParams := c.Request.URL.Query()
	if len(queryParams) > 0 {
		// Build query string from all parameters except patientId
		values := url.Values{}
		for key, vals := range queryParams {
			// Skip patientId as it's already in the path
			if key != "patientId" {
				for _, val := range vals {
					values.Add(key, val)
				}
			}
		}
		if len(values) > 0 {
			requestPath += "?" + values.Encode()
		}
	}

	// Forward request to DoseSpot API (no body for GET request)
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "GET", requestPath, nil)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

