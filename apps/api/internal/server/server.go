package server

import (
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	ai "watchpilot/internal/ai"
	aihttp "watchpilot/internal/ai/http"
	analyticsengine "watchpilot/internal/analytics"
	analyticshttp "watchpilot/internal/features/analytics/http"
	healthhttp "watchpilot/internal/features/health/http"
	movieshttp "watchpilot/internal/features/movies/http"
	moviesrepository "watchpilot/internal/features/movies/repository"
	plexhttp "watchpilot/internal/features/plex/http"
	recommendationshttp "watchpilot/internal/features/recommendations/http"
	recommendationsservice "watchpilot/internal/features/recommendations/service"
	showshttp "watchpilot/internal/features/shows/http"
	showsrepository "watchpilot/internal/features/shows/repository"
	synchttp "watchpilot/internal/features/sync/http"
	"watchpilot/internal/ollama"
	"watchpilot/internal/platform/config"
	database "watchpilot/internal/platform/database"
	plexclient "watchpilot/internal/platform/plex"
	showrecommendations "watchpilot/internal/recommendations/shows"
	tautulliclient "watchpilot/internal/tautulli"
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

	analyticsRepository := analyticsengine.NewRepository(database.DB)
	if err := analyticsRepository.AutoMigrate(); err != nil {
		return nil, err
	}

	feedbackRepository := recommendationsservice.NewFeedbackRepository(database.DB)
	if err := feedbackRepository.AutoMigrate(); err != nil {
		return nil, err
	}

	plex := plexclient.NewClient(config.Current.PlexURL, config.Current.PlexToken)
	tautulli := tautulliclient.NewClient(config.Current.TautulliURL, config.Current.TautulliAPIKey)
	analytics := analyticsengine.NewService(analyticsRepository, movies, shows, tautulli)
	recommendations := recommendationsservice.New(movies, shows, analytics, feedbackRepository)
	showRecommendations := showrecommendations.New(shows, recommendations)
	ollamaClient := ollama.NewClient(config.Current.OllamaURL, config.Current.OllamaModel)
	aiService := ai.NewService(analytics, recommendations, showRecommendations, ollamaClient)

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
	analyticshttp.RegisterRoutes(app, analytics)
	recommendationshttp.RegisterRoutes(app, recommendations, showRecommendations)
	aihttp.RegisterRoutes(app, aiService, ollamaClient)

	registerWebRoutes(app)

	return app, nil
}

func registerWebRoutes(app *fiber.App) {
	webDir := config.Current.WebDir
	if webDir == "" {
		return
	}

	indexPath := filepath.Join(webDir, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		return
	}

	app.Static("/", webDir)
	app.Get("*", func(c *fiber.Ctx) error {
		return c.SendFile(indexPath)
	})
}
