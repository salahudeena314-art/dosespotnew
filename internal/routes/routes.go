package routes

import (
	"net/http"

	"dosespot-api/internal/client"
	"dosespot-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes sets up all API routes
func RegisterRoutes(router *gin.Engine, dosespotClient *client.DoseSpotClient) {
	// Health check endpoint
	router.GET("/health", healthHandler)

	// DoseSpot API endpoints
	patientHandler := handlers.NewPatientHandler(dosespotClient)
	router.POST("/dosespot/patients", patientHandler.CreatePatient)

	clinicHandler := handlers.NewClinicHandler(dosespotClient)
	router.POST("/dosespot/clinics", clinicHandler.CreateClinic)

	providerHandler := handlers.NewProviderHandler(dosespotClient)
	router.POST("/dosespot/providers", providerHandler.CreateProvider)

	medicationHandler := handlers.NewMedicationHandler(dosespotClient)
	router.GET("/dosespot/medications/search", medicationHandler.SearchMedications)

	prescriptionHandler := handlers.NewPrescriptionHandler(dosespotClient)
	router.POST("/dosespot/prescriptions", prescriptionHandler.CreatePrescription)

	refillHandler := handlers.NewRefillHandler(dosespotClient)
	router.GET("/dosespot/refills/pending", refillHandler.GetPendingRefills)
	router.POST("/dosespot/refills/:refillId/approve", refillHandler.ApproveRefill)
	router.POST("/dosespot/refills/:refillId/deny", refillHandler.DenyRefill)

	medicationHistoryHandler := handlers.NewMedicationHistoryHandler(dosespotClient)
	router.POST("/dosespot/medication-history/consent", medicationHistoryHandler.CreateConsent)
	router.GET("/dosespot/medication-history", medicationHistoryHandler.GetMedicationHistory)
}

// healthHandler returns the health status of the API
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

