package config

import (
	"log"
	"os"
	"time"
)

// GetDurationFromEnv retrieves a time.Duration from an environment variable
// with a fallback default value. Logs a warning if parsing fails.
func GetDurationFromEnv(envKey string, defaultDuration time.Duration) time.Duration {
	envValue := os.Getenv(envKey)
	if envValue == "" {
		return defaultDuration
	}

	duration, err := time.ParseDuration(envValue)
	if err != nil {
		log.Printf("Invalid %s format: %v, defaulting to %v", envKey, err, defaultDuration)
		return defaultDuration
	}

	return duration
}
