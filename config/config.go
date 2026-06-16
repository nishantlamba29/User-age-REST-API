package config

import "os"

// Config holds all the configuration for our application.
// Each field maps to an environment variable.
// For example, DB_HOST environment variable maps to the DBHost field.
type Config struct {
	DBHost     string // MySQL server hostname
	DBPort     string // MySQL server port
	DBUser     string // MySQL username
	DBPassword string // MySQL password
	DBName     string // MySQL database name
	AppPort    string // Port our API server will listen on
}

// Load reads configuration from environment variables.
// If an environment variable is not set, it uses a default value.
// This keeps our app flexible — we can change settings without changing code.
func Load() *Config {
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "userdb"),
		AppPort:    getEnv("APP_PORT", "3000"),
	}
}

// getEnv is a helper function that reads an environment variable.
// If the variable is empty or not set, it returns the provided default value.
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
