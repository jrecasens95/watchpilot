package config

import (
	"bufio"
	"net/url"
	"os"
	"strings"
)

type AppConfig struct {
	Port           string
	WebDir         string
	DatabaseURL    string
	PlexURL        string
	PlexToken      string
	TautulliURL    string
	TautulliAPIKey string
	OllamaURL      string
	OllamaModel    string
	CORSOrigins    string
}

var Current AppConfig

func Load() {
	loadEnvFiles(".env", "apps/api/.env")

	Current = AppConfig{
		Port:           getEnv("PORT", "4000"),
		WebDir:         os.Getenv("WEB_DIR"),
		DatabaseURL:    getEnv("DATABASE_URL", "file:watchpilot.db?cache=shared&_fk=1"),
		PlexURL:        normalizeContainerURL(os.Getenv("PLEX_URL")),
		PlexToken:      os.Getenv("PLEX_TOKEN"),
		TautulliURL:    normalizeContainerURL(os.Getenv("TAUTULLI_URL")),
		TautulliAPIKey: os.Getenv("TAUTULLI_API_KEY"),
		OllamaURL:      normalizeContainerURL(getEnv("OLLAMA_URL", "http://localhost:11434")),
		OllamaModel:    getEnv("OLLAMA_MODEL", "llama3.1"),
		CORSOrigins:    getEnv("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost:3000,http://127.0.0.1:3000"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func loadEnvFiles(paths ...string) {
	for _, path := range paths {
		loadEnvFile(path)
	}
}

func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" || os.Getenv(key) != "" {
			continue
		}

		_ = os.Setenv(key, value)
	}
}

func normalizeContainerURL(rawURL string) string {
	if os.Getenv("WATCHPILOT_CONTAINER") != "true" || strings.TrimSpace(rawURL) == "" {
		return rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}

	switch parsed.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		host := "host.docker.internal"
		if port := parsed.Port(); port != "" {
			host += ":" + port
		}
		parsed.Host = host
	}

	return parsed.String()
}
