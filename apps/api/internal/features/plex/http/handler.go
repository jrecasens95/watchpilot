package http

import (
	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/platform/plex"
)

type Handler struct {
	plex *plex.Client
}

func RegisterRoutes(app fiber.Router, plexClient *plex.Client) {
	handler := Handler{plex: plexClient}

	app.Get("/plex/libraries", handler.libraries)
}

func (h Handler) libraries(c *fiber.Ctx) error {
	libraries, err := h.plex.GetLibraries()
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}

	return c.JSON(libraries)
}
