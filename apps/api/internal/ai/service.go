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
	MovieID    uint   `json:"movieId"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	Reason     string `json:"reason"`
	Confidence string `json:"confidence"`
}

type AnalyticsService interface {
	Profile(userID string) (analytics.Profile, error)
}

type RecommendationsService interface {
	Smart(userID string, limit int) ([]recommendationsservice.SmartRecommendation, error)
}

type OllamaClient interface {
	Chat(messages []ollama.ChatMessage) (string, error)
	Model() string
}

type Service struct {
	analytics       AnalyticsService
	recommendations RecommendationsService
	ollama          OllamaClient
}

type candidate struct {
	MovieID  uint     `json:"movieId"`
	Title    string   `json:"title"`
	Year     int      `json:"year"`
	Duration int      `json:"duration"`
	Genres   []string `json:"genres"`
	Summary  string   `json:"summary"`
	Score    int      `json:"score"`
	Reasons  []string `json:"reasons"`
}

func NewService(analytics AnalyticsService, recommendations RecommendationsService, ollama OllamaClient) *Service {
	return &Service{
		analytics:       analytics,
		recommendations: recommendations,
		ollama:          ollama,
	}
}

func (s *Service) Recommend(request Request) (Response, error) {
	if !isMovieContentType(request.ContentType) {
		return Response{
			Message:         "Ahora mismo las recomendaciones conversacionales solo usan peliculas de la biblioteca.",
			Recommendations: []Recommendation{},
		}, nil
	}

	profile, err := s.analytics.Profile(defaultUserID)
	if err != nil {
		return Response{}, err
	}

	smart, err := s.recommendations.Smart(defaultUserID, defaultCandidateMax)
	if err != nil {
		return Response{}, err
	}

	candidates := filterCandidates(smart, request)
	if len(candidates) == 0 {
		return Response{
			Message:         "No hay candidatos suficientes en la biblioteca para esos filtros. Prueba a relajar la duracion, generos o titulos a evitar.",
			Recommendations: []Recommendation{},
		}, nil
	}

	log.Printf("ai recommendations: sending %d candidates to Ollama: %s", len(candidates), candidateTitles(candidates))
	log.Printf("ai recommendations: using Ollama model %s", s.ollama.Model())

	start := time.Now()
	raw, err := s.ollama.Chat(buildMessages(request, profile, candidates))
	elapsed := time.Since(start)
	log.Printf("ai recommendations: Ollama response time %s", elapsed)
	if err != nil {
		return Response{}, fmt.Errorf("ollama unavailable: %w", err)
	}

	response, err := parseAIResponse(raw, candidates)
	if err != nil {
		return Response{}, err
	}

	return response, nil
}

func buildMessages(request Request, profile analytics.Profile, candidates []candidate) []ollama.ChatMessage {
	payload := struct {
		Request     Request      `json:"request"`
		UserProfile profileForAI `json:"userProfile"`
		Candidates  []candidate  `json:"candidates"`
		Rules       []string     `json:"rules"`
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
		Candidates: candidates,
		Rules: []string{
			"Elige como maximo 3 recomendaciones.",
			"Solo puedes elegir movieId presentes en candidates.",
			"No inventes peliculas, series, IDs, anos ni titulos.",
			"Responde solo JSON valido con message y recommendations.",
			"Cada confidence debe ser high, medium o low.",
		},
	}

	encoded, _ := json.Marshal(payload)
	return []ollama.ChatMessage{
		{
			Role:    "system",
			Content: "Eres WatchPilot, un recomendador local de peliculas. Responde en espanol, con criterio conversacional y estricto apego a la biblioteca enviada.",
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

func filterCandidates(recommendations []recommendationsservice.SmartRecommendation, request Request) []candidate {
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
			MovieID:  movie.ID,
			Title:    movie.Title,
			Year:     movie.Year,
			Duration: durationMinutes(movie.Duration),
			Genres:   []string(movie.Genres),
			Summary:  truncate(movie.Summary, 420),
			Score:    recommendation.Score,
			Reasons:  recommendation.Reasons,
		})
	}

	return candidates
}

func parseAIResponse(raw string, candidates []candidate) (Response, error) {
	var decoded Response
	if err := json.Unmarshal([]byte(extractJSON(raw)), &decoded); err != nil {
		return Response{}, fmt.Errorf("invalid ollama response: %w", err)
	}

	byID := make(map[uint]candidate, len(candidates))
	for _, candidate := range candidates {
		byID[candidate.MovieID] = candidate
	}

	validated := make([]Recommendation, 0, 3)
	seen := map[uint]bool{}
	for _, recommendation := range decoded.Recommendations {
		candidate, ok := byID[recommendation.MovieID]
		if !ok || seen[recommendation.MovieID] {
			continue
		}
		seen[recommendation.MovieID] = true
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

func candidateTitles(candidates []candidate) string {
	titles := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		titles = append(titles, fmt.Sprintf("%d:%s", candidate.MovieID, candidate.Title))
	}

	return strings.Join(titles, ", ")
}

func extractJSON(raw string) string {
	clean := strings.TrimSpace(raw)
	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)

	start := strings.Index(clean, "{")
	end := strings.LastIndex(clean, "}")
	if start >= 0 && end > start {
		return clean[start : end+1]
	}

	return clean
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

func isMovieContentType(contentType string) bool {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "", "movie", "movies", "pelicula", "peliculas", "película", "películas":
		return true
	default:
		return false
	}
}

func truncate(value string, limit int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}

	return string(runes[:limit]) + "..."
}
