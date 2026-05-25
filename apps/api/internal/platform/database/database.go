package database

import (
	"strings"

	"watchpilot/internal/platform/config"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() error {
	dialector := dialectorFor(config.Current.DatabaseURL)
	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return err
	}

	DB = db
	return nil
}

func dialectorFor(databaseURL string) gorm.Dialector {
	normalizedURL := strings.ToLower(strings.TrimSpace(databaseURL))
	if strings.HasPrefix(normalizedURL, "file:") || strings.HasPrefix(normalizedURL, "sqlite://") || strings.HasSuffix(normalizedURL, ".db") {
		return sqlite.Open(sqliteDSN(databaseURL))
	}

	return postgres.Open(databaseURL)
}

func sqliteDSN(databaseURL string) string {
	if strings.HasPrefix(strings.ToLower(databaseURL), "sqlite://") {
		return strings.TrimPrefix(databaseURL, "sqlite://")
	}

	return databaseURL
}
