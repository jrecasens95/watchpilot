package config

import "os"

type AppConfig struct {
	Port        string
	DatabaseURL string
	PlexURL     string
	PlexToken   string
}

var Current AppConfig

func Load() {
	Current = AppConfig{
		Port:        getEnv("PORT", "4000"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		PlexURL:     os.Getenv("PLEX_URL"),
		PlexToken:   os.Getenv("PLEX_TOKEN"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
