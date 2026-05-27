package database

import (
	"fmt"
	"strings"
	"time"

	"watchpilot/internal/platform/config"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() error {
	return ConnectWithRetry(10, 2*time.Second)
}

func ConnectWithRetry(maxAttempts int, delay time.Duration) error {
	dialector := dialectorFor(config.Current.DatabaseURL)
	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err := gorm.Open(dialector, &gorm.Config{})
		if err == nil {
			DB = db
			return nil
		}

		lastErr = err
		if attempt < maxAttempts {
			time.Sleep(delay)
		}
	}

	return fmt.Errorf("connect database after %d attempts: %w", maxAttempts, lastErr)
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
