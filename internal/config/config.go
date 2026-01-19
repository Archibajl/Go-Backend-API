package config

import (
	"fmt"
	"os"
)

// Config holds all configuration for the application
type Config struct {
	// Server configuration
	ServerPort string

	// Azure/Microsoft Graph configuration
	TenantID     string
	ClientID     string
	ClientSecret string

	// For OAuth2 web flow (optional)
	RedirectURL string

	// OneDrive specific
	OneDrivePhotosPath string

	// Authentication method: "client_credentials" or "device_code" or "interactive"
	AuthMethod string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	cfg := &Config{
		ServerPort:         getEnvOrDefault("SERVER_PORT", "8080"),
		TenantID:           os.Getenv("AZURE_TENANT_ID"),
		ClientID:           os.Getenv("AZURE_CLIENT_ID"),
		ClientSecret:       os.Getenv("AZURE_CLIENT_SECRET"),
		RedirectURL:        getEnvOrDefault("AZURE_REDIRECT_URL", "http://localhost:8080/auth/callback"),
		OneDrivePhotosPath: os.Getenv("ONEDRIVE_PHOTOS_PATH"),
		AuthMethod:         getEnvOrDefault("AZURE_AUTH_METHOD", "device_code"),
	}

	// Validate required fields
	if cfg.TenantID == "" {
		return nil, fmt.Errorf("AZURE_TENANT_ID is required")
	}
	if cfg.ClientID == "" {
		return nil, fmt.Errorf("AZURE_CLIENT_ID is required")
	}

	// Client secret is required for client_credentials flow
	if cfg.AuthMethod == "client_credentials" && cfg.ClientSecret == "" {
		return nil, fmt.Errorf("AZURE_CLIENT_SECRET is required for client_credentials auth method")
	}

	return cfg, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
