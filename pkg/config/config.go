// pkg/config/config.go: handles loading and managing application configuration from environment variables.
package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application configuration settings.
type Config struct {
	Port       string // Server port
	JWTSecret  string // JWT Secret
	DBHost     string // Database host
	DBPort     string // Database port
	DBUser     string // Database user
	DBPassword string // Database password
	DBName     string // Database name
	DBSSLMode  string // Database SSL mode

	OriginToken   string // Secret the Cloudflare Worker sends on API requests; the check is off when empty
	AuthURL       string // Base URL of the auth service
	ServiceToken  string // Secret sent and required on internal requests between the services
	StorageBucket string // Cloud Storage bucket for initiative logos; logo endpoints are unavailable when empty
}

// Load reads configuration from environment variables and validates required fields.
func Load() (*Config, error) {
	// Local configuration takes precedence over .env. Cloud Run injects
	// environment variables directly, and godotenv.Load does not overwrite them.
	_ = godotenv.Load(".env.local")
	_ = godotenv.Load()

	// Create config struct with values from environment
	cfg := &Config{
		Port:       os.Getenv("PORT"),
		JWTSecret:  os.Getenv("JWTSecret"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),

		OriginToken:   os.Getenv("ORIGIN_TOKEN"),
		AuthURL:       os.Getenv("AUTH_API_URL"),
		ServiceToken:  os.Getenv("SERVICE_TOKEN"),
		StorageBucket: os.Getenv("STORAGE_BUCKET"),
	}
	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = os.Getenv("DBSSLMode")
	}
	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = "require"
	}

	// Validate that required database fields are set
	if cfg.DBHost == "" || cfg.DBPort == "" || cfg.DBUser == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("missing required database environment variables")
	}
	if cfg.AuthURL == "" || cfg.ServiceToken == "" {
		return nil, fmt.Errorf("missing required service environment variables")
	}

	return cfg, nil
}
