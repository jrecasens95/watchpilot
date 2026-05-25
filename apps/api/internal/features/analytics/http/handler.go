package http

import (
	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/analytics"
)

type Handler struct {
	analytics *analytics.Service
}

func RegisterRoutes(app fiber.Router, analytics *analytics.Service) {
	handler := Handler{analytics: analytics}

	app.Get("/analytics/profile", handler.profile)
	app.Get("/analytics/stats", handler.stats)
}

func (h Handler) profile(c *fiber.Ctx) error {
	profile, err := h.analytics.Profile(c.Query("userId"))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(profile)
}

func (h Handler) stats(c *fiber.Ctx) error {
	stats, err := h.analytics.Stats(c.Query("userId"))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(stats)
}
