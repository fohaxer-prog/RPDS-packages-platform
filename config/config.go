// Package config contains lightweight configuration helpers for services.
package config

import "os"

// HTTPPort resolves service listen port with a fallback.
func HTTPPort(envKey, fallback string) string {
	value := os.Getenv(envKey)
	if value == "" {
		return fallback
	}
	return value
}
