package config

import "os"

// Config holds all application configuration.
type Config struct {
	// Port the HTTP server listens on. Env: PORT (default 8080).
	Port string
	// AllowedOrigin is sent as Access-Control-Allow-Origin.
	// Env: ALLOWED_ORIGIN (default "*", set it to the shop's real origin in production,
	// e.g. https://yantistore.com).
	AllowedOrigin string
	// AdminToken protects admin-only endpoints such as GET /orders/{id}.
	// Env: ADMIN_TOKEN. When empty, admin endpoints are not registered at all.
	AdminToken string
}

// Load reads the config from OS environment variables.
func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		AllowedOrigin: getEnv("ALLOWED_ORIGIN", "*"),
		AdminToken:    os.Getenv("ADMIN_TOKEN"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
