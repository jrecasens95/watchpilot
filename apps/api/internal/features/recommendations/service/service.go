package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"watchpilot/internal/features/movies/domain"
)

type MovieStore interface {
	List() ([]domain.Movie, error)
	TodayRecommendations(limit int) ([]domain.Movie, error)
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

type Service struct {
	movies MovieStore
}

func New(movies MovieStore) *Service {
	return &Service{movies: movies}
}

func (s *Service) Today() ([]domain.Movie, error) {
	return s.movies.TodayRecommendations(3)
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

	recommendations := make([]ExplainedRecommendation, 0, len(movies))
	for _, movie := range movies {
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
