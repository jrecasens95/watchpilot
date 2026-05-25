package http

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"watchpilot/internal/features/shows/repository"
)

type Handler struct {
	shows *repository.Repository
}

func RegisterRoutes(app fiber.Router, shows *repository.Repository) {
	handler := Handler{shows: shows}

	app.Get("/shows", handler.list)
	app.Get("/shows/:id", handler.get)
	app.Get("/shows/:id/episodes", handler.episodes)
}

func (h Handler) list(c *fiber.Ctx) error {
	shows, err := h.shows.List()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(shows)
}

func (h Handler) get(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid show id")
	}

	show, err := h.shows.Get(uint(id))
	if err == gorm.ErrRecordNotFound {
		return fiber.NewError(fiber.StatusNotFound, "show not found")
	}
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(show)
}

func (h Handler) episodes(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid show id")
	}

	episodes, err := h.shows.Episodes(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(episodes)
}
