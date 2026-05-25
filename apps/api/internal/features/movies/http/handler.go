package http

import (
	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/features/movies/repository"
)

type Handler struct {
	movies *repository.Repository
}

func RegisterRoutes(app fiber.Router, movies *repository.Repository) {
	handler := Handler{movies: movies}

	app.Get("/movies", handler.list)
}

func (h Handler) list(c *fiber.Ctx) error {
	movies, err := h.movies.List()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(movies)
}
