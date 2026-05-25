package shows

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"watchpilot/internal/analytics"
	recommendationsservice "watchpilot/internal/features/recommendations/service"
	showdomain "watchpilot/internal/features/shows/domain"
)

type Store interface {
	List() ([]showdomain.Show, error)
	NextEpisode(showID uint) (*showdomain.ShowEpisode, error)
}

type FeedbackSource interface {
	FeedbackSummary(userID string) (recommendationsservice.FeedbackSummary, error)
}

type Filters struct {
	Mood               string
	MaxEpisodeDuration int
	Status             string
	Genres             []string
	Limit              int
	UserID             string
}

type Recommendation struct {
	ID          uint         `json:"id"`
	Title       string       `json:"title"`
	Year        int          `json:"year"`
	Status      string       `json:"status"`
	Score       int          `json:"score"`
	Confidence  string       `json:"confidence"`
	NextEpisode *EpisodeInfo `json:"nextEpisode,omitempty"`
	Progress    Progress     `json:"progress"`
	Reasons     []string     `json:"reasons"`
}

type EpisodeInfo struct {
	SeasonNumber  int    `json:"seasonNumber"`
	EpisodeNumber int    `json:"episodeNumber"`
	Title         string `json:"title"`
	Duration      int    `json:"duration"`
}

type Progress struct {
	WatchedEpisodes   int `json:"watchedEpisodes"`
	TotalEpisodes     int `json:"totalEpisodes"`
	UnwatchedEpisodes int `json:"unwatchedEpisodes"`
	Percentage        int `json:"percentage"`
}

type Response struct {
	Message         string           `json:"message,omitempty"`
	Recommendations []Recommendation `json:"recommendations"`
}

type Service struct {
	store    Store
	feedback FeedbackSource
}

func New(store Store, feedback FeedbackSource) *Service {
	return &Service{store: store, feedback: feedback}
}

func (s *Service) Recommend(filters Filters) (Response, error) {
	if filters.Limit <= 0 {
		filters.Limit = 5
	}
	if filters.UserID == "" {
		filters.UserID = analytics.DefaultUserID
	}

	items, err := s.store.List()
	if err != nil {
		return Response{}, err
	}

	feedback := recommendationsservice.FeedbackSummary{}
	if s.feedback != nil {
		feedback, err = s.feedback.FeedbackSummary(filters.UserID)
		if err != nil {
			return Response{}, err
		}
	}

	hasEpisodeData := false
	recommendations := make([]Recommendation, 0, len(items))
	for _, show := range items {
		if show.TotalEpisodes > 0 || show.EpisodeCount > 0 {
			hasEpisodeData = true
		}
		if !matchesFilters(show, filters) || isHidden(show.ID, feedback) {
			continue
		}

		nextEpisode, err := s.store.NextEpisode(show.ID)
		if err != nil {
			return Response{}, err
		}
		score, reasons := score(show, nextEpisode, filters, feedback, time.Now())
		if score <= 0 {
			continue
		}

		recommendations = append(recommendations, Recommendation{
			ID:          show.ID,
			Title:       show.Title,
			Year:        show.Year,
			Status:      show.Status,
			Score:       int(score + 0.5),
			Confidence:  confidenceFor(score, len(reasons)),
			NextEpisode: episodeInfo(nextEpisode),
			Progress: Progress{
				WatchedEpisodes:   show.WatchedEpisodes,
				TotalEpisodes:     totalEpisodes(show),
				UnwatchedEpisodes: show.UnwatchedEpisodes,
				Percentage:        progressPercentage(show),
			},
			Reasons: reasons,
		})
	}

	sort.SliceStable(recommendations, func(i, j int) bool {
		if recommendations[i].Score == recommendations[j].Score {
			return recommendations[i].Progress.UnwatchedEpisodes < recommendations[j].Progress.UnwatchedEpisodes
		}
		return recommendations[i].Score > recommendations[j].Score
	})
	if len(recommendations) > filters.Limit {
		recommendations = recommendations[:filters.Limit]
	}

	response := Response{Recommendations: recommendations}
	if !hasEpisodeData {
		response.Message = "Necesitas sincronizar episodios de series para recomendaciones precisas."
	}

	return response, nil
}

func matchesFilters(show showdomain.Show, filters Filters) bool {
	status := strings.TrimSpace(filters.Status)
	if status != "" && status != "all" && show.Status != status {
		return false
	}
	genres := normalizeStrings(filters.Genres)
	if len(genres) > 0 && !hasAnyGenre(show.Genres, genres) {
		return false
	}

	return true
}

func score(show showdomain.Show, nextEpisode *showdomain.ShowEpisode, filters Filters, feedback recommendationsservice.FeedbackSummary, now time.Time) (float64, []string) {
	value := 30.0 + show.Rating*4
	reasons := []string{}

	switch show.Status {
	case showdomain.StatusInProgress:
		value += 30
		reasons = append(reasons, "Tienes la serie empezada")
		if show.UnwatchedEpisodes > 0 && show.UnwatchedEpisodes <= 4 {
			value += 18
			reasons = append(reasons, fmt.Sprintf("Solo te quedan %d episodios", show.UnwatchedEpisodes))
		} else if show.UnwatchedEpisodes <= 10 {
			value += 8
			reasons = append(reasons, "Puedes avanzar sin una temporada enorme por delante")
		}
	case showdomain.StatusNotStarted:
		value += 10
		if show.Rating >= 7 {
			value += 14
			reasons = append(reasons, "Es una serie no empezada con buena puntuacion")
		}
		if !show.AddedAt.IsZero() && now.Sub(show.AddedAt) > 120*24*time.Hour {
			value += 8
			reasons = append(reasons, "Lleva tiempo en tu biblioteca sin empezar")
		}
	case showdomain.StatusCompleted:
		value -= 60
	case showdomain.StatusAbandoned:
		value -= 35
	}

	duration := show.AverageEpisodeDuration
	if nextEpisode != nil && nextEpisode.Duration > 0 {
		duration = nextEpisode.Duration
	}
	maxDuration := normalizeDuration(filters.MaxEpisodeDuration)
	if duration > 0 {
		reasons = append(reasons, fmt.Sprintf("Cada episodio dura unos %d minutos", durationMinutes(duration)))
		if maxDuration > 0 && duration <= maxDuration {
			value += 14
		}
		if maxDuration > 0 && duration > maxDuration {
			value -= 22
		}
	}
	if maxDuration > 0 && show.UnwatchedEpisodes > 12 {
		value -= 12
	}

	if hasAnyGenre(show.Genres, likedGenres(feedback)) {
		value += 14
		reasons = append(reasons, "Encaja con generos que has valorado bien")
	}
	if hasAnyGenre(show.Genres, dislikedGenres(feedback)) {
		value -= 18
	}
	if hasAnyGenre(show.Genres, genresForMood(filters.Mood)) {
		value += 8
		reasons = append(reasons, "Encaja con el mood que has pedido")
	}
	value += feedbackScore(show.ID, feedback, &reasons)

	if recentlyTouched(show.ID, feedback) {
		value -= 10
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "Es una serie compatible con tu biblioteca y filtros")
	}
	if value > 100 {
		value = 100
	}

	return value, reasons
}

func feedbackScore(showID uint, feedback recommendationsservice.FeedbackSummary, reasons *[]string) float64 {
	value := 0.0
	for _, item := range feedback.RecentFeedback {
		if item.MediaType != "show" || item.MediaID != showID {
			continue
		}
		switch item.Action {
		case "like", "want_to_watch":
			value += 12
			*reasons = append(*reasons, "Tu feedback reciente la favorece")
		case "not_now":
			value -= 8
		case "dislike":
			value -= 20
		}
	}

	return value
}

func episodeInfo(episode *showdomain.ShowEpisode) *EpisodeInfo {
	if episode == nil {
		return nil
	}

	return &EpisodeInfo{
		SeasonNumber:  episode.SeasonNumber,
		EpisodeNumber: episode.EpisodeNumber,
		Title:         episode.Title,
		Duration:      episode.Duration,
	}
}

func isHidden(showID uint, feedback recommendationsservice.FeedbackSummary) bool {
	for _, id := range feedback.HiddenMediaIDs {
		if id == showID {
			return true
		}
	}
	for _, item := range feedback.RecentFeedback {
		if item.MediaType == "show" && item.MediaID == showID && item.Action == "hide" {
			return true
		}
	}

	return false
}

func recentlyTouched(showID uint, feedback recommendationsservice.FeedbackSummary) bool {
	for _, item := range feedback.RecentFeedback {
		if item.MediaType == "show" && item.MediaID == showID && (item.Action == "not_now" || item.Action == "hide") {
			return true
		}
	}

	return false
}

func likedGenres(feedback recommendationsservice.FeedbackSummary) []string {
	values := make([]string, 0, len(feedback.MostLikedGenres))
	for _, item := range feedback.MostLikedGenres {
		values = append(values, item.Genre)
	}
	return normalizeStrings(values)
}

func dislikedGenres(feedback recommendationsservice.FeedbackSummary) []string {
	values := make([]string, 0, len(feedback.MostDislikedGenres))
	for _, item := range feedback.MostDislikedGenres {
		values = append(values, item.Genre)
	}
	return normalizeStrings(values)
}

func totalEpisodes(show showdomain.Show) int {
	if show.TotalEpisodes > 0 {
		return show.TotalEpisodes
	}
	return show.EpisodeCount
}

func progressPercentage(show showdomain.Show) int {
	total := totalEpisodes(show)
	if total <= 0 {
		return 0
	}
	return int((float64(show.WatchedEpisodes)/float64(total))*100 + 0.5)
}

func confidenceFor(score float64, reasonCount int) string {
	if score >= 78 && reasonCount >= 3 {
		return "high"
	}
	if score >= 55 && reasonCount >= 2 {
		return "medium"
	}
	return "low"
}

func hasAnyGenre(showGenres []string, wanted []string) bool {
	genres := normalizeStrings(showGenres)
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
	if value <= 1000 {
		return value
	}
	return int((time.Duration(value) * time.Millisecond).Minutes())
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
