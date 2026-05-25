package http

import (
	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/features/shows/repository"
)

type Handler struct {
	shows *repository.Repository
}

func RegisterRoutes(app fiber.Router, shows *repository.Repository) {
	handler := Handler{shows: shows}

	app.Get("/shows", handler.list)
}

func (h Handler) list(c *fiber.Ctx) error {
	shows, err := h.shows.List()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(shows)
}
