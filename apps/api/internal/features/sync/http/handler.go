package http

import (
	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/features/movies/repository"
	showsrepository "watchpilot/internal/features/shows/repository"
	"watchpilot/internal/platform/plex"
)

type Handler struct {
	movies *repository.Repository
	shows  *showsrepository.Repository
	plex   *plex.Client
}

func RegisterRoutes(app fiber.Router, movies *repository.Repository, shows *showsrepository.Repository, plexClient *plex.Client) {
	handler := Handler{movies: movies, shows: shows, plex: plexClient}

	app.Post("/sync/movies/:sectionId", handler.syncMovies)
	app.Post("/sync/shows/:sectionId", handler.syncShows)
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

func (h Handler) syncShows(c *fiber.Ctx) error {
	sectionID := c.Params("sectionId")
	shows, episodesByShow, err := h.plex.GetShowsWithEpisodes(sectionID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}

	if err := h.shows.UpsertShowsWithEpisodes(shows, episodesByShow); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	episodeCount := 0
	for _, episodes := range episodesByShow {
		episodeCount += len(episodes)
	}

	return c.JSON(fiber.Map{
		"synced":   len(shows),
		"episodes": episodeCount,
	})
}
