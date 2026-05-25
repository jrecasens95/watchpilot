package http

import (
	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/features/recommendations/service"
)

type Handler struct {
	recommendations *service.Service
}

func RegisterRoutes(app fiber.Router, recommendations *service.Service) {
	handler := Handler{recommendations: recommendations}

	app.Get("/recommendations/today", handler.today)
	app.Get("/recommendations/smart", handler.smart)
	app.Post("/recommendations/ask", handler.ask)
	app.Post("/recommendations/feedback", handler.feedback)
	app.Get("/recommendations/feedback/stats", handler.feedbackStats)
}

func (h Handler) today(c *fiber.Ctx) error {
	movies, err := h.recommendations.Today()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(movies)
}

func (h Handler) ask(c *fiber.Ctx) error {
	var filters service.AskFilters
	if err := c.BodyParser(&filters); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	recommendations, err := h.recommendations.Ask(filters)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"filters":         filters,
		"recommendations": recommendations,
	})
}

func (h Handler) smart(c *fiber.Ctx) error {
	recommendations, err := h.recommendations.Smart(c.Query("userId"), c.QueryInt("limit", 5))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"recommendations": recommendations,
	})
}

func (h Handler) feedback(c *fiber.Ctx) error {
	var payload service.FeedbackPayload
	if err := c.BodyParser(&payload); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	feedback, duplicate, err := h.recommendations.RecordFeedback(c.Query("userId"), payload)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(fiber.Map{
		"feedback":  feedback,
		"duplicate": duplicate,
	})
}

func (h Handler) feedbackStats(c *fiber.Ctx) error {
	stats, err := h.recommendations.FeedbackStats(c.Query("userId"))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(stats)
}
