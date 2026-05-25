package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	healthhttp "watchpilot/internal/features/health/http"
	movieshttp "watchpilot/internal/features/movies/http"
	moviesrepository "watchpilot/internal/features/movies/repository"
	plexhttp "watchpilot/internal/features/plex/http"
	recommendationshttp "watchpilot/internal/features/recommendations/http"
	recommendationsservice "watchpilot/internal/features/recommendations/service"
	showshttp "watchpilot/internal/features/shows/http"
	showsrepository "watchpilot/internal/features/shows/repository"
	synchttp "watchpilot/internal/features/sync/http"
	"watchpilot/internal/platform/config"
	database "watchpilot/internal/platform/database"
	plexclient "watchpilot/internal/platform/plex"
)

func New() (*fiber.App, error) {
	if err := database.Connect(); err != nil {
		return nil, err
	}

	movies := moviesrepository.New(database.DB)
	if err := movies.AutoMigrate(); err != nil {
		return nil, err
	}

	shows := showsrepository.New(database.DB)
	if err := shows.AutoMigrate(); err != nil {
		return nil, err
	}

	recommendations := recommendationsservice.New(movies)
	plex := plexclient.NewClient(config.Current.PlexURL, config.Current.PlexToken)

	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: config.Current.CORSOrigins,
		AllowMethods: "GET,POST,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	healthhttp.RegisterRoutes(app)
	plexhttp.RegisterRoutes(app, plex)
	synchttp.RegisterRoutes(app, movies, shows, plex)
	movieshttp.RegisterRoutes(app, movies)
	showshttp.RegisterRoutes(app, shows)
	recommendationshttp.RegisterRoutes(app, recommendations)

	return app, nil
}
