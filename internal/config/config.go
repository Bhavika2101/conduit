package config

import (
	"os"
	"strconv"
)

// Config holds application configuration
type Config struct {
	ServerPort string
	LogLevel   string
	BufferSize int
	EnableHTTP bool
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	config := &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		BufferSize: getEnvAsInt("BUFFER_SIZE", 100),
		EnableHTTP: getEnvAsBool("ENABLE_HTTP", true),
	}

	return config
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultVal
}
