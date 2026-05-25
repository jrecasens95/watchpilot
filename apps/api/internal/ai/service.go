package ai

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"watchpilot/internal/analytics"
	moviedomain "watchpilot/internal/features/movies/domain"
	recommendationsservice "watchpilot/internal/features/recommendations/service"
	"watchpilot/internal/ollama"
	showrecommendations "watchpilot/internal/recommendations/shows"
)

const (
	defaultUserID       = analytics.DefaultUserID
	defaultCandidateMax = 12
)

type Request struct {
	Mood        string   `json:"mood"`
	MaxDuration int      `json:"maxDuration"`
	ContentType string   `json:"contentType"`
	Context     string   `json:"context"`
	Avoid       []string `json:"avoid"`
	Genres      []string `json:"genres"`
}

type Response struct {
	Message         string           `json:"message"`
	Recommendations []Recommendation `json:"recommendations"`
}

type Recommendation struct {
	MediaID     uint                             `json:"mediaId"`
	MediaType   string                           `json:"mediaType"`
	MovieID     uint                             `json:"movieId,omitempty"`
	ShowID      uint                             `json:"showId,omitempty"`
	Title       string                           `json:"title"`
	Year        int                              `json:"year"`
	Reason      string                           `json:"reason"`
	Confidence  string                           `json:"confidence"`
	Status      string                           `json:"status,omitempty"`
	NextEpisode *showrecommendations.EpisodeInfo `json:"nextEpisode,omitempty"`
	Progress    *showrecommendations.Progress    `json:"progress,omitempty"`
}

type AnalyticsService interface {
	Profile(userID string) (analytics.Profile, error)
}

type RecommendationsService interface {
	Smart(userID string, limit int) ([]recommendationsservice.SmartRecommendation, error)
	FeedbackSummary(userID string) (recommendationsservice.FeedbackSummary, error)
}

type ShowRecommendationsService interface {
	Recommend(filters showrecommendations.Filters) (showrecommendations.Response, error)
}

type OllamaClient interface {
	Chat(messages []ollama.ChatMessage) (string, error)
	Model() string
}

type Service struct {
	analytics           AnalyticsService
	recommendations     RecommendationsService
	showRecommendations ShowRecommendationsService
	ollama              OllamaClient
}

type candidate struct {
	MediaID                uint                             `json:"mediaId"`
	MediaType              string                           `json:"mediaType"`
	MovieID                uint                             `json:"movieId,omitempty"`
	ShowID                 uint                             `json:"showId,omitempty"`
	Title                  string                           `json:"title"`
	Year                   int                              `json:"year"`
	Duration               int                              `json:"duration,omitempty"`
	Genres                 []string                         `json:"genres,omitempty"`
	Summary                string                           `json:"summary,omitempty"`
	Score                  int                              `json:"score"`
	Reasons                []string                         `json:"reasons"`
	Status                 string                           `json:"status,omitempty"`
	WatchedEpisodes        int                              `json:"watchedEpisodes,omitempty"`
	UnwatchedEpisodes      int                              `json:"unwatchedEpisodes,omitempty"`
	TotalEpisodes          int                              `json:"totalEpisodes,omitempty"`
	AverageEpisodeDuration int                              `json:"averageEpisodeDuration,omitempty"`
	NextEpisode            *showrecommendations.EpisodeInfo `json:"nextEpisode,omitempty"`
}

func NewService(analytics AnalyticsService, recommendations RecommendationsService, showRecommendations ShowRecommendationsService, ollama OllamaClient) *Service {
	return &Service{
		analytics:           analytics,
		recommendations:     recommendations,
		showRecommendations: showRecommendations,
		ollama:              ollama,
	}
}

func (s *Service) Recommend(request Request) (Response, error) {
	request = normalizeContentRequest(request)

	profile, err := s.analytics.Profile(defaultUserID)
	if err != nil {
		return Response{}, err
	}

	feedbackSummary, err := s.recommendations.FeedbackSummary(defaultUserID)
	if err != nil {
		return Response{}, err
	}

	candidates, message, err := s.candidatesFor(request)
	if err != nil {
		return Response{}, err
	}
	if len(candidates) == 0 {
		if message == "" {
			message = "No hay candidatos suficientes en la biblioteca para esos filtros. Prueba a relajar la duracion, generos o titulos a evitar."
		}
		return Response{
			Message:         message,
			Recommendations: []Recommendation{},
		}, nil
	}

	log.Printf("ai recommendations: sending %d candidates to Ollama: %s", len(candidates), candidateTitles(candidates))
	log.Printf("ai recommendations: using Ollama model %s", s.ollama.Model())

	start := time.Now()
	raw, err := s.ollama.Chat(buildMessages(request, profile, candidates, feedbackSummary))
	elapsed := time.Since(start)
	log.Printf("ai recommendations: Ollama response time %s", elapsed)
	if err != nil {
		return Response{}, fmt.Errorf("ollama unavailable: %w", err)
	}

	response, err := parseAIResponse(raw, candidates)
	if err != nil {
		log.Printf("ai recommendations: invalid Ollama response, using fallback: %v", err)
		return fallbackResponse(candidates), nil
	}

	return response, nil
}

func buildMessages(request Request, profile analytics.Profile, candidates []candidate, feedback recommendationsservice.FeedbackSummary) []ollama.ChatMessage {
	payload := struct {
		Request       Request                                `json:"request"`
		UserProfile   profileForAI                           `json:"userProfile"`
		Feedback      recommendationsservice.FeedbackSummary `json:"feedback"`
		Candidates    []candidate                            `json:"candidates"`
		NeverSendRule string                                 `json:"neverSendRule"`
		Rules         []string                               `json:"rules"`
	}{
		Request: request,
		UserProfile: profileForAI{
			FavoriteGenres:     []string(profile.FavoriteGenres),
			FavoriteActors:     []string(profile.FavoriteActors),
			FavoriteDirectors:  []string(profile.FavoriteDirectors),
			PreferredDuration:  durationMinutes(profile.PreferredDuration),
			PreferredWatchTime: profile.PreferredWatchTime,
			BingeWatcher:       profile.BingeWatcher,
			CompletionRate:     profile.CompletionRate,
			WatchSessionCount:  profile.WatchSessionCount,
		},
		Feedback:      feedback,
		Candidates:    candidates,
		NeverSendRule: "Los contenidos ocultos por feedback ya han sido excluidos de candidates y nunca deben recomendarse.",
		Rules: []string{
			"Elige como maximo 3 recomendaciones.",
			"Solo puedes elegir mediaId presentes en candidates.",
			"No inventes peliculas, series, IDs, anos ni titulos.",
			"Si request.contentType es show, recomienda solo series de candidates y usa su progreso, estado y nextEpisode.",
			"Usa feedback.recentFeedback, feedback.mostLikedGenres y feedback.mostDislikedGenres para ajustar el criterio.",
			"Responde solo un objeto JSON valido, sin markdown, sin explicaciones y sin texto antes o despues.",
			"El objeto JSON debe tener exactamente esta forma: {\"message\":\"texto\",\"recommendations\":[{\"mediaId\":123,\"mediaType\":\"movie\",\"reason\":\"texto\",\"confidence\":\"high\"}]}",
			"Cada confidence debe ser high, medium o low.",
		},
	}

	encoded, _ := json.Marshal(payload)
	return []ollama.ChatMessage{
		{
			Role:    "system",
			Content: "Eres WatchPilot, un recomendador local de peliculas y series de una biblioteca Plex. Responde en espanol, con criterio conversacional y estricto apego a la biblioteca enviada. Tu salida debe ser solo JSON valido.",
		},
		{
			Role:    "user",
			Content: string(encoded),
		},
	}
}

type profileForAI struct {
	FavoriteGenres     []string `json:"favoriteGenres"`
	FavoriteActors     []string `json:"favoriteActors"`
	FavoriteDirectors  []string `json:"favoriteDirectors"`
	PreferredDuration  int      `json:"preferredDuration"`
	PreferredWatchTime int      `json:"preferredWatchTime"`
	BingeWatcher       bool     `json:"bingeWatcher"`
	CompletionRate     float64  `json:"completionRate"`
	WatchSessionCount  int      `json:"watchSessionCount"`
}

func (s *Service) candidatesFor(request Request) ([]candidate, string, error) {
	if request.ContentType == "show" {
		if s.showRecommendations == nil {
			return nil, "El recomendador de series no esta configurado.", nil
		}
		response, err := s.showRecommendations.Recommend(showrecommendations.Filters{
			Mood:               request.Mood,
			MaxEpisodeDuration: request.MaxDuration,
			Genres:             request.Genres,
			Limit:              defaultCandidateMax,
			UserID:             defaultUserID,
		})
		if err != nil {
			return nil, "", err
		}
		return filterShowCandidates(response.Recommendations, request), response.Message, nil
	}

	smart, err := s.recommendations.Smart(defaultUserID, defaultCandidateMax)
	if err != nil {
		return nil, "", err
	}
	return filterMovieCandidates(smart, request), "", nil
}

func filterMovieCandidates(recommendations []recommendationsservice.SmartRecommendation, request Request) []candidate {
	maxDuration := normalizeDuration(request.MaxDuration)
	genres := normalizeStrings(request.Genres)
	avoid := normalizeStrings(request.Avoid)

	candidates := make([]candidate, 0, len(recommendations))
	for _, recommendation := range recommendations {
		movie := recommendation.Movie
		if maxDuration > 0 && movie.Duration > maxDuration {
			continue
		}
		if len(genres) > 0 && !hasAnyGenre(movie.Genres, genres) {
			continue
		}
		if shouldAvoid(movie.Title, avoid) {
			continue
		}

		candidates = append(candidates, candidate{
			MediaID:   movie.ID,
			MediaType: "movie",
			MovieID:   movie.ID,
			Title:     movie.Title,
			Year:      movie.Year,
			Duration:  durationMinutes(movie.Duration),
			Genres:    []string(movie.Genres),
			Summary:   truncate(movie.Summary, 420),
			Score:     recommendation.Score,
			Reasons:   recommendation.Reasons,
		})
	}

	return candidates
}

func filterShowCandidates(recommendations []showrecommendations.Recommendation, request Request) []candidate {
	avoid := normalizeStrings(request.Avoid)

	candidates := make([]candidate, 0, len(recommendations))
	for _, recommendation := range recommendations {
		if shouldAvoid(recommendation.Title, avoid) {
			continue
		}
		duration := 0
		if recommendation.NextEpisode != nil {
			duration = durationMinutes(recommendation.NextEpisode.Duration)
		}

		candidates = append(candidates, candidate{
			MediaID:           recommendation.ID,
			MediaType:         "show",
			ShowID:            recommendation.ID,
			Title:             recommendation.Title,
			Year:              recommendation.Year,
			Duration:          duration,
			Score:             recommendation.Score,
			Reasons:           recommendation.Reasons,
			Status:            recommendation.Status,
			WatchedEpisodes:   recommendation.Progress.WatchedEpisodes,
			UnwatchedEpisodes: recommendation.Progress.UnwatchedEpisodes,
			TotalEpisodes:     recommendation.Progress.TotalEpisodes,
			NextEpisode:       recommendation.NextEpisode,
		})
	}

	return candidates
}

func parseAIResponse(raw string, candidates []candidate) (Response, error) {
	var decoded Response
	extracted, ok := extractJSON(raw)
	if !ok {
		return Response{}, fmt.Errorf("missing JSON object")
	}
	if err := json.Unmarshal([]byte(extracted), &decoded); err != nil {
		return Response{}, fmt.Errorf("invalid ollama response: %w", err)
	}

	byID := make(map[uint]candidate, len(candidates))
	for _, candidate := range candidates {
		byID[candidate.MediaID] = candidate
	}

	validated := make([]Recommendation, 0, 3)
	seen := map[uint]bool{}
	for _, recommendation := range decoded.Recommendations {
		mediaID := recommendation.MediaID
		if mediaID == 0 {
			mediaID = recommendation.MovieID
		}
		if mediaID == 0 {
			mediaID = recommendation.ShowID
		}
		candidate, ok := byID[mediaID]
		if !ok || seen[mediaID] {
			continue
		}
		seen[mediaID] = true
		recommendation.MediaID = candidate.MediaID
		recommendation.MediaType = candidate.MediaType
		recommendation.MovieID = candidate.MovieID
		recommendation.ShowID = candidate.ShowID
		recommendation.Status = candidate.Status
		recommendation.NextEpisode = candidate.NextEpisode
		if candidate.MediaType == "show" {
			recommendation.Progress = &showrecommendations.Progress{
				WatchedEpisodes:   candidate.WatchedEpisodes,
				TotalEpisodes:     candidate.TotalEpisodes,
				UnwatchedEpisodes: candidate.UnwatchedEpisodes,
				Percentage:        progressPercentage(candidate.WatchedEpisodes, candidate.TotalEpisodes),
			}
		}
		recommendation.Title = candidate.Title
		recommendation.Year = candidate.Year
		recommendation.Confidence = normalizeConfidence(recommendation.Confidence)
		if strings.TrimSpace(recommendation.Reason) == "" {
			recommendation.Reason = strings.Join(candidate.Reasons, " ")
		}
		validated = append(validated, recommendation)
		if len(validated) == 3 {
			break
		}
	}

	if decoded.Message == "" {
		decoded.Message = "He elegido estas opciones de tu biblioteca."
	}
	if len(validated) == 0 {
		decoded.Message = "Ollama no devolvio recomendaciones validas dentro de los candidatos enviados."
	}
	decoded.Recommendations = validated

	return decoded, nil
}

func fallbackResponse(candidates []candidate) Response {
	limit := 3
	if len(candidates) < limit {
		limit = len(candidates)
	}

	recommendations := make([]Recommendation, 0, limit)
	for _, candidate := range candidates[:limit] {
		reason := strings.Join(candidate.Reasons, " ")
		if strings.TrimSpace(reason) == "" {
			reason = "Encaja con tus preferencias recientes y esta disponible en tu biblioteca."
		}

		recommendations = append(recommendations, Recommendation{
			MediaID:     candidate.MediaID,
			MediaType:   candidate.MediaType,
			MovieID:     candidate.MovieID,
			ShowID:      candidate.ShowID,
			Title:       candidate.Title,
			Year:        candidate.Year,
			Reason:      reason,
			Confidence:  "medium",
			Status:      candidate.Status,
			NextEpisode: candidate.NextEpisode,
		})
		if candidate.MediaType == "show" {
			recommendations[len(recommendations)-1].Progress = &showrecommendations.Progress{
				WatchedEpisodes:   candidate.WatchedEpisodes,
				TotalEpisodes:     candidate.TotalEpisodes,
				UnwatchedEpisodes: candidate.UnwatchedEpisodes,
				Percentage:        progressPercentage(candidate.WatchedEpisodes, candidate.TotalEpisodes),
			}
		}
	}

	return Response{
		Message:         "La IA local no devolvio JSON valido, asi que he usado las mejores opciones calculadas por WatchPilot.",
		Recommendations: recommendations,
	}
}

func progressPercentage(watched int, total int) int {
	if total <= 0 {
		return 0
	}
	return int((float64(watched)/float64(total))*100 + 0.5)
}

func candidateTitles(candidates []candidate) string {
	titles := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		titles = append(titles, fmt.Sprintf("%s:%d:%s", candidate.MediaType, candidate.MediaID, candidate.Title))
	}

	return strings.Join(titles, ", ")
}

func extractJSON(raw string) (string, bool) {
	clean := strings.TrimSpace(raw)
	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)

	start := strings.Index(clean, "{")
	end := strings.LastIndex(clean, "}")
	if start >= 0 && end > start {
		return clean[start : end+1], true
	}

	if strings.HasPrefix(clean, "{") && strings.HasSuffix(clean, "}") {
		return clean, true
	}

	return "", false
}

func normalizeConfidence(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "high", "medium", "low":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "medium"
	}
}

func shouldAvoid(title string, avoid []string) bool {
	normalizedTitle := strings.ToLower(strings.TrimSpace(title))
	for _, value := range avoid {
		if value != "" && strings.Contains(normalizedTitle, value) {
			return true
		}
	}

	return false
}

func hasAnyGenre(movieGenres moviedomain.StringList, wanted []string) bool {
	genres := normalizeStrings([]string(movieGenres))
	for _, genre := range genres {
		for _, candidate := range wanted {
			if genre == candidate {
				return true
			}
		}
	}

	return false
}

func normalizeStrings(values []string) []string {
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		clean := strings.ToLower(strings.TrimSpace(value))
		if clean != "" {
			normalized = append(normalized, clean)
		}
	}

	return normalized
}

func normalizeDuration(value int) int {
	if value <= 0 {
		return 0
	}
	if value <= 1000 {
		return int((time.Duration(value) * time.Minute).Milliseconds())
	}

	return value
}

func durationMinutes(value int) int {
	if value <= 0 {
		return 0
	}
	if value <= 1000 {
		return value
	}

	return int((time.Duration(value) * time.Millisecond).Minutes())
}

func normalizeContentRequest(request Request) Request {
	switch strings.ToLower(strings.TrimSpace(request.ContentType)) {
	case "", "movie", "movies", "pelicula", "peliculas", "película", "películas":
		request.ContentType = "movie"
	case "any", "all", "cualquiera", "todo":
		request.ContentType = "movie"
	case "show", "shows", "serie", "series":
		request.ContentType = "show"
	default:
		request.ContentType = "movie"
	}

	return request
}

func truncate(value string, limit int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}

	return string(runes[:limit]) + "..."
}
