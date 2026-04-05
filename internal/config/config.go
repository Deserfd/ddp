package config

import (
	"os"
	"path/filepath"
)

const (
	defaultDBPath             = "var/lib/honeypot/honeytokens.db"
	defaultLogPath            = "/var/log/honeypot/activations.log"
	defaultMockRegistryDir    = "var/mock-registry"
	defaultBrowserMarkersDir  = "var/browser-credentials"
	defaultExecutableFileMode = 0o755
)

type Config struct {
	DBPath            string
	LogPath           string
	MockRegistryDir   string
	BrowserMarkersDir string
}

func Load() Config {
	return Config{
		DBPath:            getEnv("HONEYPOT_DB_PATH", defaultDBPath),
		LogPath:           getEnv("HONEYPOT_LOG_PATH", defaultLogPath),
		MockRegistryDir:   getEnv("HONEYPOT_REGISTRY_DIR", defaultMockRegistryDir),
		BrowserMarkersDir: getEnv("HONEYPOT_BROWSER_DIR", defaultBrowserMarkersDir),
	}
}

func EnsureRuntimePaths(cfg Config) error {
	dirs := []string{
		filepath.Dir(cfg.DBPath),
		cfg.MockRegistryDir,
		cfg.BrowserMarkersDir,
	}

	for _, dir := range dirs {
		if dir == "." || dir == "" {
			continue
		}

		if err := os.MkdirAll(dir, defaultExecutableFileMode); err != nil {
			return err
		}
	}

	return nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
