package config

import (
	"os"
)

// Config holds application configuration
type Config struct {
	Port                string
	Environment         string
	DoseSpotBaseURL     string
	DoseSpotSubKey      string
}

// Load reads configuration from environment variables
func Load() *Config {
	return &Config{
		Port:            getEnv("PORT", "8080"),
		Environment:     getEnv("ENVIRONMENT", "development"),
		DoseSpotBaseURL: getEnv("DOSESPOT_BASE_URL", ""),
		DoseSpotSubKey:  getEnv("DOSESPOT_SUBSCRIPTION_KEY", ""),
	}
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

