package handlers

import (
	"dosespot-api/internal/client"
	"fmt"
	"net/url"

	"github.com/gin-gonic/gin"
)

// RefillHandler handles refill-related requests
type RefillHandler struct {
	client *client.DoseSpotClient
}

// NewRefillHandler creates a new refill handler
func NewRefillHandler(client *client.DoseSpotClient) *RefillHandler {
	return &RefillHandler{
		client: client,
	}
}

// GetPendingRefills handles GET /dosespot/refills/pending
func (h *RefillHandler) GetPendingRefills(c *gin.Context) {
	// Build path with query parameters
	requestPath := "/api/refills/pending"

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

// ApproveRefill handles POST /dosespot/refills/{refillId}/approve
func (h *RefillHandler) ApproveRefill(c *gin.Context) {
	// Get refillId from path parameter
	refillId := c.Param("refillId")
	if refillId == "" {
		c.JSON(400, gin.H{"error": "refillId path parameter is required"})
		return
	}

	// Parse JSON body if present (validates JSON format but no business rules)
	var jsonBody interface{}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&jsonBody); err != nil {
			c.JSON(400, gin.H{"error": "invalid JSON body"})
			return
		}
	}

	// Build path with refillId
	requestPath := fmt.Sprintf("/api/refills/%s/approve", refillId)

	// Forward request to DoseSpot API
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "POST", requestPath, jsonBody)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

// DenyRefill handles POST /dosespot/refills/{refillId}/deny
func (h *RefillHandler) DenyRefill(c *gin.Context) {
	// Get refillId from path parameter
	refillId := c.Param("refillId")
	if refillId == "" {
		c.JSON(400, gin.H{"error": "refillId path parameter is required"})
		return
	}

	// Parse JSON body if present (validates JSON format but no business rules)
	var jsonBody interface{}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&jsonBody); err != nil {
			c.JSON(400, gin.H{"error": "invalid JSON body"})
			return
		}
	}

	// Build path with refillId
	requestPath := fmt.Sprintf("/api/refills/%s/deny", refillId)

	// Forward request to DoseSpot API
	responseBody, statusCode, err := h.client.Do(c.Request.Context(), "POST", requestPath, jsonBody)
	if err != nil {
		c.JSON(502, gin.H{"error": "upstream request failed", "details": err.Error()})
		return
	}

	// Return response as-is
	c.Data(statusCode, "application/json", responseBody)
}

