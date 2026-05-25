package http

import (
	"sort"
	"strings"

	"github.com/gofiber/fiber/v2"

	"watchpilot/internal/features/recommendations/service"
	showrecommendations "watchpilot/internal/recommendations/shows"
)

type Handler struct {
	recommendations     *service.Service
	showRecommendations *showrecommendations.Service
}

func RegisterRoutes(app fiber.Router, recommendations *service.Service, showRecommendations *showrecommendations.Service) {
	handler := Handler{recommendations: recommendations, showRecommendations: showRecommendations}

	app.Get("/recommendations/today", handler.today)
	app.Get("/recommendations/smart", handler.smart)
	app.Get("/recommendations/shows", handler.shows)
	app.Post("/recommendations/ask", handler.ask)
	app.Post("/recommendations/feedback", handler.feedback)
	app.Get("/recommendations/feedback/stats", handler.feedbackStats)
}

func (h Handler) shows(c *fiber.Ctx) error {
	if h.showRecommendations == nil {
		return fiber.NewError(fiber.StatusInternalServerError, "show recommendations are not configured")
	}

	response, err := h.showRecommendations.Recommend(showrecommendations.Filters{
		Mood:               c.Query("mood"),
		MaxEpisodeDuration: c.QueryInt("maxEpisodeDuration"),
		Status:             c.Query("status"),
		Genres:             splitQueryValues(c.Query("genres")),
		Limit:              c.QueryInt("limit", 5),
		UserID:             c.Query("userId"),
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(response)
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
	if strings.EqualFold(c.Query("contentType"), "any") || strings.EqualFold(c.Query("contentType"), "all") {
		return h.smartAny(c)
	}

	recommendations, err := h.recommendations.Smart(c.Query("userId"), c.QueryInt("limit", 5))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"recommendations": recommendations,
	})
}

func (h Handler) smartAny(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 5)
	if limit <= 0 {
		limit = 5
	}

	movies, err := h.recommendations.Smart(c.Query("userId"), limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	showsResponse, err := h.showRecommendations.Recommend(showrecommendations.Filters{
		Limit:  limit,
		UserID: c.Query("userId"),
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	type mixedRecommendation struct {
		MediaType  string                              `json:"mediaType"`
		Movie      any                                 `json:"movie,omitempty"`
		Show       *showrecommendations.Recommendation `json:"show,omitempty"`
		Title      string                              `json:"title"`
		Score      int                                 `json:"score"`
		Reasons    []string                            `json:"reasons"`
		Confidence string                              `json:"confidence"`
	}

	mixed := make([]mixedRecommendation, 0, len(movies)+len(showsResponse.Recommendations))
	for _, movie := range movies {
		mixed = append(mixed, mixedRecommendation{
			MediaType:  "movie",
			Movie:      movie.Movie,
			Title:      movie.Title,
			Score:      movie.Score,
			Reasons:    movie.Reasons,
			Confidence: movie.Confidence,
		})
	}
	for _, show := range showsResponse.Recommendations {
		item := show
		mixed = append(mixed, mixedRecommendation{
			MediaType:  "show",
			Show:       &item,
			Title:      show.Title,
			Score:      show.Score,
			Reasons:    show.Reasons,
			Confidence: show.Confidence,
		})
	}
	sort.SliceStable(mixed, func(i, j int) bool {
		return mixed[i].Score > mixed[j].Score
	})
	if len(mixed) > limit {
		mixed = mixed[:limit]
	}

	return c.JSON(fiber.Map{
		"message":         showsResponse.Message,
		"recommendations": mixed,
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

func splitQueryValues(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		clean := strings.TrimSpace(part)
		if clean != "" {
			values = append(values, clean)
		}
	}

	return values
}
