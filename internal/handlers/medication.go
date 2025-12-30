package handlers

import (
	"dosespot-api/internal/client"
	"net/url"

	"github.com/gin-gonic/gin"
)

// MedicationHandler handles medication-related requests
type MedicationHandler struct {
	client *client.DoseSpotClient
}

// NewMedicationHandler creates a new medication handler
func NewMedicationHandler(client *client.DoseSpotClient) *MedicationHandler {
	return &MedicationHandler{
		client: client,
	}
}

// SearchMedications handles GET /dosespot/medications/search
func (h *MedicationHandler) SearchMedications(c *gin.Context) {
	// Build path with query parameters
	requestPath := "/api/medications/search"
	
	// Get all query parameters and append them to the path
	queryParams := c.Request.URL.Query()
	if len(queryParams) > 0 {
		// Build query string from all parameters
		values := url.Values{}
		for key, vals := range queryParams {
			for _, val := range vals {
				values.Add(key, val)
			}
		}
		requestPath += "?" + values.Encode()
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

