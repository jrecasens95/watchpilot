package server

import (
	"github.com/gofiber/fiber/v2"

	healthhttp "watchpilot/internal/features/health/http"
	database "watchpilot/internal/platform/database"
)

func New() (*fiber.App, error) {
	if err := database.Connect(); err != nil {
		return nil, err
	}
	app := fiber.New()

	healthhttp.RegisterRoutes(app)


	return app, nil
}
