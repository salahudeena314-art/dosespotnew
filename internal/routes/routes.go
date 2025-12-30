package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up all API routes
func RegisterRoutes(router *gin.Engine) {
	// Health check endpoint
	router.GET("/health", healthHandler)
}

// healthHandler returns the health status of the API
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

