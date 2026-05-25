package http

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/ai"
	"watchpilot/internal/ollama"
)

type Handler struct {
	ai     *ai.Service
	ollama *ollama.Client
}

func RegisterRoutes(app fiber.Router, aiService *ai.Service, ollamaClient *ollama.Client) {
	handler := Handler{
		ai:     aiService,
		ollama: ollamaClient,
	}

	app.Post("/ai/recommend", handler.recommend)
	app.Get("/ai/status", handler.status)
}

func (h Handler) recommend(c *fiber.Ctx) error {
	var request ai.Request
	if err := c.BodyParser(&request); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	response, err := h.ai.Recommend(request)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}

	return c.JSON(response)
}

func (h Handler) status(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	status := h.ollama.Status(ctx)
	code := fiber.StatusOK
	if !status.Available {
		code = fiber.StatusServiceUnavailable
	}

	return c.Status(code).JSON(status)
}
