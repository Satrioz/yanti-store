package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Config holds all application configuration, read from the environment.
type Config struct {
	// Port the HTTP server listens on. Env: PORT (default 8080).
	Port string
	// DataDir holds the database, uploaded photos and backups.
	// Env: DATA_DIR (default ./data).
	DataDir string
	// FrontendDir is the shop's static files folder.
	// Env: FRONTEND_DIR (default ../frontend).
	FrontendDir string
	// PublicURL is the shop's public address, used in link previews and
	// to turn on Secure cookies. Env: PUBLIC_URL (e.g. https://yantistore.com).
	PublicURL string
	// AllowedOrigin enables CORS for a frontend served elsewhere.
	// Env: ALLOWED_ORIGIN (default empty = same origin only).
	AllowedOrigin string
	// AdminUsername / AdminPassword create the first admin account when the
	// database has none. Env: ADMIN_USERNAME (default admin), ADMIN_PASSWORD.
	AdminUsername string
	AdminPassword string
	// TrustProxy reads the client IP from X-Forwarded-For (set it when
	// running behind a reverse proxy such as Caddy, Nginx or Fly.io).
	// Env: TRUST_PROXY=1.
	TrustProxy bool
	// BackupKeep is how many daily backups to keep. Env: BACKUP_KEEP (default 14).
	BackupKeep string
}

// Load reads the config from OS environment variables.
func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		DataDir:       getEnv("DATA_DIR", "data"),
		FrontendDir:   getEnv("FRONTEND_DIR", filepath.Join("..", "frontend")),
		PublicURL:     strings.TrimSuffix(os.Getenv("PUBLIC_URL"), "/"),
		AllowedOrigin: os.Getenv("ALLOWED_ORIGIN"),
		AdminUsername: getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		TrustProxy:    os.Getenv("TRUST_PROXY") == "1" || os.Getenv("TRUST_PROXY") == "true",
		BackupKeep:    getEnv("BACKUP_KEEP", "14"),
	}
}

// DBPath is the SQLite file inside DataDir.
func (c *Config) DBPath() string { return filepath.Join(c.DataDir, "yanti.db") }

// UploadDir is where product photos are stored.
func (c *Config) UploadDir() string { return filepath.Join(c.DataDir, "uploads") }

// BackupDir is where daily database backups go.
func (c *Config) BackupDir() string { return filepath.Join(c.DataDir, "backups") }

// SecureCookies is true when the shop is served over HTTPS.
func (c *Config) SecureCookies() bool { return strings.HasPrefix(c.PublicURL, "https://") }

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
