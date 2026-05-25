package http

import (
	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/features/movies/repository"
	"watchpilot/internal/platform/plex"
)

type Handler struct {
	movies *repository.Repository
	plex   *plex.Client
}

func RegisterRoutes(app fiber.Router, movies *repository.Repository, plexClient *plex.Client) {
	handler := Handler{movies: movies, plex: plexClient}

	app.Post("/sync/movies/:sectionId", handler.syncMovies)
}

func (h Handler) syncMovies(c *fiber.Ctx) error {
	sectionID := c.Params("sectionId")
	movies, err := h.plex.GetMovies(sectionID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}

	if err := h.movies.UpsertMany(movies); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"synced": len(movies),
	})
}
