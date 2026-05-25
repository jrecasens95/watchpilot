package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"watchpilot/internal/analytics"
	"watchpilot/internal/features/movies/domain"
	showdomain "watchpilot/internal/features/shows/domain"
)

type MovieStore interface {
	List() ([]domain.Movie, error)
	TodayRecommendations(limit int) ([]domain.Movie, error)
}

type ShowStore interface {
	List() ([]showdomain.Show, error)
}

type AskFilters struct {
	Mood          string   `json:"mood"`
	MaxDuration   int      `json:"maxDuration"`
	ContentType   string   `json:"contentType"`
	Genres        []string `json:"genres"`
	OnlyUnwatched bool     `json:"onlyUnwatched"`
}

type ExplainedRecommendation struct {
	Movie       domain.Movie `json:"movie"`
	Score       float64      `json:"score"`
	Explanation string       `json:"explanation"`
}

type SmartRecommendation struct {
	Movie      domain.Movie `json:"movie"`
	Title      string       `json:"title"`
	Score      int          `json:"score"`
	Reasons    []string     `json:"reasons"`
	Confidence string       `json:"confidence"`
}

type AnalyticsService interface {
	Profile(userID string) (analytics.Profile, error)
	LatestRecommendation(userID string, movieID uint) (*analytics.RecommendationHistory, error)
	RecordRecommendations(userID string, movieIDs []uint, recommendedAt time.Time) error
}

type Service struct {
	movies    MovieStore
	shows     ShowStore
	analytics AnalyticsService
	feedback  *FeedbackRepository
}

func New(movies MovieStore, shows ShowStore, analytics AnalyticsService, feedback *FeedbackRepository) *Service {
	return &Service{movies: movies, shows: shows, analytics: analytics, feedback: feedback}
}

func (s *Service) Today() ([]domain.Movie, error) {
	movies, err := s.movies.List()
	if err != nil {
		return nil, err
	}

	insights, err := s.feedbackInsights(analytics.DefaultUserID)
	if err != nil {
		return nil, err
	}

	filtered := make([]domain.Movie, 0, len(movies))
	for _, movie := range movies {
		if movie.Watched || insights.isSuppressed(movie.ID) {
			continue
		}
		filtered = append(filtered, movie)
	}

	sort.SliceStable(filtered, func(i, j int) bool {
		leftShort := filtered[i].Duration > 0 && filtered[i].Duration < int((120*time.Minute).Milliseconds())
		rightShort := filtered[j].Duration > 0 && filtered[j].Duration < int((120*time.Minute).Milliseconds())
		if leftShort != rightShort {
			return leftShort
		}
		if filtered[i].Rating == filtered[j].Rating {
			return filtered[i].AddedAt.Before(filtered[j].AddedAt)
		}
		return filtered[i].Rating > filtered[j].Rating
	})

	if len(filtered) > 3 {
		filtered = filtered[:3]
	}

	return filtered, nil
}

func (s *Service) Ask(filters AskFilters) ([]ExplainedRecommendation, error) {
	if !isMovieContentType(filters.ContentType) {
		return []ExplainedRecommendation{}, nil
	}

	movies, err := s.movies.List()
	if err != nil {
		return nil, err
	}

	maxDuration := normalizeDuration(filters.MaxDuration)
	requestedGenres := normalizeStrings(filters.Genres)
	moodGenres := genresForMood(filters.Mood)
	insights, err := s.feedbackInsights(analytics.DefaultUserID)
	if err != nil {
		return nil, err
	}

	recommendations := make([]ExplainedRecommendation, 0, len(movies))
	for _, movie := range movies {
		if insights.isSuppressed(movie.ID) {
			continue
		}
		if filters.OnlyUnwatched && movie.Watched {
			continue
		}
		if maxDuration > 0 && movie.Duration > maxDuration {
			continue
		}
		if len(requestedGenres) > 0 && !hasAnyGenre(movie.Genres, requestedGenres) {
			continue
		}

		score, reasons := scoreMovie(movie, filters, maxDuration, requestedGenres, moodGenres)
		score += insights.askScoreAdjustment(movie, time.Now())
		recommendations = append(recommendations, ExplainedRecommendation{
			Movie:       movie,
			Score:       score,
			Explanation: strings.Join(reasons, " "),
		})
	}

	sort.SliceStable(recommendations, func(i, j int) bool {
		return recommendations[i].Score > recommendations[j].Score
	})

	if len(recommendations) > 3 {
		recommendations = recommendations[:3]
	}

	return recommendations, nil
}

func (s *Service) Smart(userID string, limit int) ([]SmartRecommendation, error) {
	if limit <= 0 {
		limit = 5
	}
	if userID == "" {
		userID = analytics.DefaultUserID
	}

	movies, err := s.movies.List()
	if err != nil {
		return nil, err
	}

	profile := analytics.Profile{UserID: userID}
	if s.analytics != nil {
		if calculated, err := s.analytics.Profile(userID); err == nil {
			profile = calculated
		} else {
			return nil, err
		}
	}

	now := time.Now()
	insights, err := s.feedbackInsights(userID)
	if err != nil {
		return nil, err
	}

	recommendations := make([]SmartRecommendation, 0, len(movies))
	for _, movie := range movies {
		if movie.Watched || insights.isSuppressed(movie.ID) {
			continue
		}

		score, reasons := s.smartScore(movie, profile, userID, now, insights)
		recommendations = append(recommendations, SmartRecommendation{
			Movie:      movie,
			Title:      movie.Title,
			Score:      score,
			Reasons:    reasons,
			Confidence: confidenceFor(score, len(reasons), profile.WatchSessionCount),
		})
	}

	sort.SliceStable(recommendations, func(i, j int) bool {
		if recommendations[i].Score == recommendations[j].Score {
			return recommendations[i].Movie.Rating > recommendations[j].Movie.Rating
		}
		return recommendations[i].Score > recommendations[j].Score
	})

	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	if s.analytics != nil {
		movieIDs := make([]uint, 0, len(recommendations))
		for _, recommendation := range recommendations {
			movieIDs = append(movieIDs, recommendation.Movie.ID)
		}
		_ = s.analytics.RecordRecommendations(userID, movieIDs, now.UTC())
	}

	return recommendations, nil
}

func scoreMovie(movie domain.Movie, filters AskFilters, maxDuration int, requestedGenres []string, moodGenres []string) (float64, []string) {
	score := movie.Rating
	reasons := []string{}

	if movie.Rating > 0 {
		reasons = append(reasons, fmt.Sprintf("Tiene un rating sólido de %.1f.", movie.Rating))
	}
	if filters.OnlyUnwatched && !movie.Watched {
		score += 2
		reasons = append(reasons, "Está marcada como no vista.")
	}
	if maxDuration > 0 && movie.Duration <= maxDuration {
		score += 2
		reasons = append(reasons, "Encaja con la duración máxima que pediste.")
	}
	if len(requestedGenres) > 0 && hasAnyGenre(movie.Genres, requestedGenres) {
		score += 3
		reasons = append(reasons, "Coincide con tus géneros seleccionados.")
	}
	if len(moodGenres) > 0 && hasAnyGenre(movie.Genres, moodGenres) {
		score += 2
		reasons = append(reasons, fmt.Sprintf("Su tono encaja con un mood %q.", filters.Mood))
	}
	if !movie.AddedAt.IsZero() {
		ageDays := time.Since(movie.AddedAt).Hours() / 24
		if ageDays > 180 {
			score += 1.5
			reasons = append(reasons, "Lleva tiempo en la biblioteca esperando su momento.")
		} else if ageDays > 30 {
			score += 0.75
			reasons = append(reasons, "No es de las incorporaciones más recientes.")
		}
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "Es una opción compatible con los filtros indicados.")
	}

	return score, reasons
}

func (s *Service) smartScore(movie domain.Movie, profile analytics.Profile, userID string, now time.Time, insights feedbackInsights) (int, []string) {
	score := 35.0 + movie.Rating*4
	reasons := []string{}

	if movie.Rating > 0 {
		reasons = append(reasons, fmt.Sprintf("Tiene una valoración sólida de %.1f.", movie.Rating))
	}

	if hasAnyGenre(movie.Genres, normalizeStrings([]string(profile.FavoriteGenres))) {
		score += 18
		reasons = append(reasons, fmt.Sprintf("Encaja con tus géneros favoritos: %s.", joinMatches([]string(movie.Genres), []string(profile.FavoriteGenres))))
	}

	score += insights.smartScoreAdjustment(movie, now, &reasons)

	if hasAnyPerson(movie.Actors, profile.FavoriteActors) {
		score += 10
		reasons = append(reasons, "Aparecen actores que se repiten en tu historial.")
	}

	if hasAnyPerson(movie.Directors, profile.FavoriteDirectors) {
		score += 12
		reasons = append(reasons, "Sueles ver contenido de directores similares.")
	}

	if profile.PreferredDuration > 0 && movie.Duration > 0 {
		diff := abs(movie.Duration - profile.PreferredDuration)
		if diff <= int((20 * time.Minute).Milliseconds()) {
			score += 10
			reasons = append(reasons, "La duración encaja muy bien con lo que sueles terminar.")
		} else if diff <= int((45 * time.Minute).Milliseconds()) {
			score += 5
			reasons = append(reasons, "La duración está cerca de tu patrón habitual.")
		}
	}

	if profile.PreferredWatchTime == now.Hour() {
		score += 7
		reasons = append(reasons, "Esta hora coincide con tu franja habitual de visionado.")
	} else if profile.PreferredWatchTime > 0 && abs(profile.PreferredWatchTime-now.Hour()) <= 2 {
		score += 4
		reasons = append(reasons, "Es una buena franja para tus hábitos recientes.")
	}

	if containsString(profile.PreferredWeekdays, now.Weekday().String()) {
		score += 6
		reasons = append(reasons, "Este día de la semana suele funcionar bien para ti.")
	}

	if profile.BingeWatcher && movie.Duration <= int((140*time.Minute).Milliseconds()) {
		score += 4
		reasons = append(reasons, "Encaja con sesiones largas sin ser excesiva.")
	}

	if s.analytics != nil {
		if latest, err := s.analytics.LatestRecommendation(userID, movie.ID); err == nil && latest != nil {
			daysSince := now.Sub(latest.RecommendedAt).Hours() / 24
			if daysSince < 2 {
				score -= 35
			} else if daysSince < 14 {
				score -= 18
			} else if daysSince > 30 {
				score += 5
				reasons = append(reasons, "Hace tiempo que no te la recomendamos.")
			}
		}
	}

	score += semanticSimilarityPlaceholder(movie, profile)
	if profile.WatchSessionCount == 0 {
		reasons = append(reasons, "Aún faltan hábitos reales; usamos rating y biblioteca como base.")
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "Es contenido no visto con buena afinidad general.")
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return int(score + 0.5), reasons
}

func semanticSimilarityPlaceholder(movie domain.Movie, profile analytics.Profile) float64 {
	if len(movie.Genres) == 0 || len(profile.FavoriteGenres) == 0 {
		return 0
	}

	return 3
}

func confidenceFor(score int, reasonCount int, watchSessionCount int) string {
	if score >= 80 && reasonCount >= 3 && watchSessionCount >= 5 {
		return "high"
	}
	if score >= 60 && reasonCount >= 2 {
		return "medium"
	}

	return "low"
}

func hasAnyPerson(people domain.StringList, favorites domain.StringList) bool {
	normalizedPeople := normalizeStrings([]string(people))
	normalizedFavorites := normalizeStrings([]string(favorites))
	for _, person := range normalizedPeople {
		for _, favorite := range normalizedFavorites {
			if person == favorite {
				return true
			}
		}
	}

	return false
}

func joinMatches(values []string, candidates []string) string {
	matches := []string{}
	normalizedCandidates := normalizeStrings(candidates)
	for _, value := range values {
		clean := strings.ToLower(strings.TrimSpace(value))
		for _, candidate := range normalizedCandidates {
			if clean == candidate {
				matches = append(matches, value)
			}
		}
	}
	if len(matches) == 0 {
		return "tu perfil"
	}
	if len(matches) > 2 {
		matches = matches[:2]
	}

	return strings.Join(matches, ", ")
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}

	return false
}

func abs(value int) int {
	if value < 0 {
		return -value
	}

	return value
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

func isMovieContentType(contentType string) bool {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "", "movie", "movies", "pelicula", "películas", "peliculas":
		return true
	default:
		return false
	}
}

func genresForMood(mood string) []string {
	switch strings.ToLower(strings.TrimSpace(mood)) {
	case "relaxed", "chill", "tranquilo", "tranquila":
		return []string{"comedy", "animation", "family", "romance"}
	case "intense", "intenso", "adrenalina":
		return []string{"action", "thriller", "crime", "war"}
	case "thoughtful", "reflexivo", "profundo":
		return []string{"drama", "documentary", "history"}
	case "fun", "divertido", "ligero":
		return []string{"comedy", "adventure", "animation"}
	case "scary", "terror", "miedo":
		return []string{"horror", "thriller"}
	default:
		return nil
	}
}

func hasAnyGenre(movieGenres domain.StringList, wanted []string) bool {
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
