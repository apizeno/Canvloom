package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Config holds runtime configuration for the Canvloom server.
type Config struct {
	Addr          string
	Env           string
	DataDir       string
	DBPath        string
	AssetsDir     string
	StaticDir     string
	AllowedOrigin string
	MasterKey     string
}

// Load reads configuration from environment variables with local-first defaults.
func Load() Config {
	dataDir := getEnv("CANVLOOM_DATA_DIR", "./data")
	dbPath := getEnv("CANVLOOM_DB_PATH", filepath.Join(dataDir, "canvloom.db"))
	assetsDir := getEnv("CANVLOOM_ASSETS_DIR", filepath.Join(dataDir, "assets"))

	return Config{
		// Bind to localhost by default for local-first security.
		Addr:          getEnv("CANVLOOM_ADDR", "127.0.0.1:8080"),
		Env:           strings.ToLower(getEnv("CANVLOOM_ENV", "development")),
		DataDir:       dataDir,
		DBPath:        dbPath,
		AssetsDir:     assetsDir,
		StaticDir:     getEnv("CANVLOOM_STATIC_DIR", ""),
		AllowedOrigin: getEnv("CANVLOOM_ALLOWED_ORIGIN", "http://localhost:5173"),
		MasterKey:     getEnv("CANVLOOM_MASTER_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
