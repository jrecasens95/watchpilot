package service

import (
	"errors"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"watchpilot/internal/analytics"
	"watchpilot/internal/features/movies/domain"
	showdomain "watchpilot/internal/features/shows/domain"
)

const (
	ActionWantToWatch    = "want_to_watch"
	ActionNotNow         = "not_now"
	ActionAlreadyWatched = "already_watched"
	ActionHide           = "hide"
	ActionLike           = "like"
	ActionDislike        = "dislike"
)

var allowedFeedbackActions = map[string]bool{
	ActionWantToWatch:    true,
	ActionNotNow:         true,
	ActionAlreadyWatched: true,
	ActionHide:           true,
	ActionLike:           true,
	ActionDislike:        true,
}

type RecommendationFeedback struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"userId" gorm:"index;not null;default:'default'"`
	MediaID   uint      `json:"mediaId" gorm:"index;not null"`
	MediaType string    `json:"mediaType" gorm:"index;not null"`
	Action    string    `json:"action" gorm:"index;not null"`
	Reason    string    `json:"reason"`
	Context   string    `json:"context"`
	Mood      string    `json:"mood" gorm:"index"`
	CreatedAt time.Time `json:"createdAt" gorm:"index;not null"`
}

func (RecommendationFeedback) TableName() string {
	return "recommendation_feedback"
}

type FeedbackPayload struct {
	MediaID   uint   `json:"mediaId"`
	MediaType string `json:"mediaType"`
	Action    string `json:"action"`
	Reason    string `json:"reason"`
	Context   string `json:"context"`
	Mood      string `json:"mood"`
}

type FeedbackStats struct {
	TotalLikes         int              `json:"totalLikes"`
	TotalDislikes      int              `json:"totalDislikes"`
	HiddenCount        int              `json:"hiddenCount"`
	MostLikedGenres    []GenreCount     `json:"mostLikedGenres"`
	MostDislikedGenres []GenreCount     `json:"mostDislikedGenres"`
	CommonMoods        []MoodCount      `json:"commonMoods"`
	RecentFeedback     []FeedbackRecent `json:"recentFeedback"`
}

type GenreCount struct {
	Genre string `json:"genre"`
	Count int    `json:"count"`
}

type MoodCount struct {
	Mood  string `json:"mood"`
	Count int    `json:"count"`
}

type FeedbackRecent struct {
	ID        uint      `json:"id"`
	MediaID   uint      `json:"mediaId"`
	MediaType string    `json:"mediaType"`
	Title     string    `json:"title"`
	Action    string    `json:"action"`
	Reason    string    `json:"reason"`
	Context   string    `json:"context"`
	Mood      string    `json:"mood"`
	CreatedAt time.Time `json:"createdAt"`
}

type FeedbackSummary struct {
	RecentFeedback     []FeedbackRecent `json:"recentFeedback"`
	MostLikedGenres    []GenreCount     `json:"mostLikedGenres"`
	MostDislikedGenres []GenreCount     `json:"mostDislikedGenres"`
	HiddenMediaIDs     []uint           `json:"hiddenMediaIds"`
}

type FeedbackRepository struct {
	db *gorm.DB
}

func NewFeedbackRepository(db *gorm.DB) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

func (r *FeedbackRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&RecommendationFeedback{})
}

func (s *Service) RecordFeedback(userID string, payload FeedbackPayload) (RecommendationFeedback, bool, error) {
	if s.feedback == nil {
		return RecommendationFeedback{}, false, errors.New("feedback repository is not configured")
	}

	feedback := RecommendationFeedback{
		UserID:    normalizeUserID(userID),
		MediaID:   payload.MediaID,
		MediaType: normalizeMediaType(payload.MediaType),
		Action:    strings.ToLower(strings.TrimSpace(payload.Action)),
		Reason:    strings.TrimSpace(payload.Reason),
		Context:   strings.TrimSpace(payload.Context),
		Mood:      strings.TrimSpace(payload.Mood),
		CreatedAt: time.Now().UTC(),
	}

	if feedback.MediaID == 0 {
		return RecommendationFeedback{}, false, errors.New("mediaId is required")
	}
	if feedback.MediaType != "movie" && feedback.MediaType != "show" {
		return RecommendationFeedback{}, false, errors.New("mediaType must be movie or show")
	}
	if !allowedFeedbackActions[feedback.Action] {
		return RecommendationFeedback{}, false, errors.New("invalid feedback action")
	}

	var existing RecommendationFeedback
	err := s.feedback.db.
		Where("user_id = ? AND media_id = ? AND media_type = ? AND action = ? AND created_at >= ?",
			feedback.UserID,
			feedback.MediaID,
			feedback.MediaType,
			feedback.Action,
			feedback.CreatedAt.Add(-5*time.Minute),
		).
		Order("created_at DESC").
		First(&existing).Error
	if err == nil {
		return existing, true, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return RecommendationFeedback{}, false, err
	}

	return feedback, false, s.feedback.db.Create(&feedback).Error
}

func (s *Service) FeedbackStats(userID string) (FeedbackStats, error) {
	insights, err := s.feedbackInsights(userID)
	if err != nil {
		return FeedbackStats{}, err
	}

	return FeedbackStats{
		TotalLikes:         insights.actionTotals[ActionLike],
		TotalDislikes:      insights.actionTotals[ActionDislike],
		HiddenCount:        len(insights.byAction[ActionHide]),
		MostLikedGenres:    genreCounts(insights.likedGenres, 5),
		MostDislikedGenres: genreCounts(insights.dislikedGenres, 5),
		CommonMoods:        moodCounts(insights.moods, 5),
		RecentFeedback:     insights.recent,
	}, nil
}

func (s *Service) FeedbackSummary(userID string) (FeedbackSummary, error) {
	insights, err := s.feedbackInsights(userID)
	if err != nil {
		return FeedbackSummary{}, err
	}

	hidden := make([]uint, 0, len(insights.byAction[ActionHide]))
	for mediaID := range insights.byAction[ActionHide] {
		hidden = append(hidden, mediaID)
	}
	sort.Slice(hidden, func(i, j int) bool { return hidden[i] < hidden[j] })

	return FeedbackSummary{
		RecentFeedback:     insights.recent,
		MostLikedGenres:    genreCounts(insights.likedGenres, 5),
		MostDislikedGenres: genreCounts(insights.dislikedGenres, 5),
		HiddenMediaIDs:     hidden,
	}, nil
}

type feedbackInsights struct {
	items          []RecommendationFeedback
	recent         []FeedbackRecent
	byAction       map[string]map[uint]RecommendationFeedback
	actionTotals   map[string]int
	likedGenres    map[string]int
	wantedGenres   map[string]int
	dislikedGenres map[string]int
	moods          map[string]int
}

func (s *Service) feedbackInsights(userID string) (feedbackInsights, error) {
	insights := feedbackInsights{
		byAction:       map[string]map[uint]RecommendationFeedback{},
		actionTotals:   map[string]int{},
		likedGenres:    map[string]int{},
		wantedGenres:   map[string]int{},
		dislikedGenres: map[string]int{},
		moods:          map[string]int{},
	}
	if s.feedback == nil {
		return insights, nil
	}

	var items []RecommendationFeedback
	if err := s.feedback.db.
		Where("user_id = ?", normalizeUserID(userID)).
		Order("created_at DESC").
		Limit(500).
		Find(&items).Error; err != nil {
		return insights, err
	}
	insights.items = items

	movies, err := s.movies.List()
	if err != nil {
		return insights, err
	}
	moviesByID := make(map[uint]domain.Movie, len(movies))
	for _, movie := range movies {
		moviesByID[movie.ID] = movie
	}
	showsByID := map[uint]showdomain.Show{}
	if s.shows != nil {
		shows, err := s.shows.List()
		if err != nil {
			return insights, err
		}
		showsByID = make(map[uint]showdomain.Show, len(shows))
		for _, show := range shows {
			showsByID[show.ID] = show
		}
	}

	for index, item := range items {
		insights.actionTotals[item.Action]++
		if insights.byAction[item.Action] == nil {
			insights.byAction[item.Action] = map[uint]RecommendationFeedback{}
		}
		if _, ok := insights.byAction[item.Action][item.MediaID]; !ok {
			insights.byAction[item.Action][item.MediaID] = item
		}

		mood := strings.ToLower(strings.TrimSpace(item.Mood))
		if mood != "" {
			insights.moods[mood]++
		}

		movie, hasMovie := moviesByID[item.MediaID]
		if hasMovie && item.MediaType == "movie" {
			switch item.Action {
			case ActionLike:
				addGenreCounts(insights.likedGenres, movie.Genres)
			case ActionWantToWatch:
				addGenreCounts(insights.wantedGenres, movie.Genres)
			case ActionDislike:
				addGenreCounts(insights.dislikedGenres, movie.Genres)
			}
		}
		show, hasShow := showsByID[item.MediaID]
		if hasShow && item.MediaType == "show" {
			switch item.Action {
			case ActionLike:
				addGenreCounts(insights.likedGenres, show.Genres)
			case ActionWantToWatch:
				addGenreCounts(insights.wantedGenres, show.Genres)
			case ActionDislike:
				addGenreCounts(insights.dislikedGenres, show.Genres)
			}
		}

		if index < 12 {
			recent := FeedbackRecent{
				ID:        item.ID,
				MediaID:   item.MediaID,
				MediaType: item.MediaType,
				Action:    item.Action,
				Reason:    item.Reason,
				Context:   item.Context,
				Mood:      item.Mood,
				CreatedAt: item.CreatedAt,
			}
			if hasMovie {
				recent.Title = movie.Title
			}
			if hasShow && item.MediaType == "show" {
				recent.Title = show.Title
			}
			insights.recent = append(insights.recent, recent)
		}
	}

	return insights, nil
}

func (f feedbackInsights) isSuppressed(movieID uint) bool {
	return f.hasAction(ActionHide, movieID) || f.hasAction(ActionAlreadyWatched, movieID)
}

func (f feedbackInsights) hasAction(action string, movieID uint) bool {
	byMediaID, ok := f.byAction[action]
	if !ok {
		return false
	}
	_, ok = byMediaID[movieID]
	return ok
}

func (f feedbackInsights) askScoreAdjustment(movie domain.Movie, now time.Time) float64 {
	score := 0.0
	score += f.genreAffinity(movie.Genres)
	if feedback, ok := f.byAction[ActionNotNow][movie.ID]; ok && now.Sub(feedback.CreatedAt) < 14*24*time.Hour {
		score -= 4
	}
	if f.hasAction(ActionDislike, movie.ID) {
		score -= 8
	}
	return score
}

func (f feedbackInsights) smartScoreAdjustment(movie domain.Movie, now time.Time, reasons *[]string) float64 {
	score := f.genreAffinity(movie.Genres)
	if score > 0 {
		*reasons = append(*reasons, "Aprendimos que sueles responder bien a generos parecidos.")
	}
	if score < 0 {
		*reasons = append(*reasons, "Bajamos afinidad por generos que rechazaste antes.")
	}

	if feedback, ok := f.byAction[ActionNotNow][movie.ID]; ok && now.Sub(feedback.CreatedAt) < 14*24*time.Hour {
		score -= 22
		*reasons = append(*reasons, "La marcaste como no ahora recientemente.")
	}
	if f.hasAction(ActionDislike, movie.ID) {
		score -= 35
		*reasons = append(*reasons, "La marcaste como no me gusta.")
	}
	if f.hasAction(ActionWantToWatch, movie.ID) {
		score += 18
		*reasons = append(*reasons, "La marcaste como pendiente para verla.")
	}

	return score
}

func (f feedbackInsights) genreAffinity(genres domain.StringList) float64 {
	score := 0.0
	for _, genre := range normalizeStrings([]string(genres)) {
		score += float64(f.likedGenres[genre]) * 6
		score += float64(f.wantedGenres[genre]) * 4
		score -= float64(f.dislikedGenres[genre]) * 5
	}
	return score
}

func addGenreCounts(counts map[string]int, genres domain.StringList) {
	for _, genre := range normalizeStrings([]string(genres)) {
		counts[genre]++
	}
}

func genreCounts(counts map[string]int, limit int) []GenreCount {
	values := make([]GenreCount, 0, len(counts))
	for genre, count := range counts {
		values = append(values, GenreCount{Genre: genre, Count: count})
	}
	sort.SliceStable(values, func(i, j int) bool {
		if values[i].Count == values[j].Count {
			return values[i].Genre < values[j].Genre
		}
		return values[i].Count > values[j].Count
	})
	if len(values) > limit {
		values = values[:limit]
	}
	return values
}

func moodCounts(counts map[string]int, limit int) []MoodCount {
	values := make([]MoodCount, 0, len(counts))
	for mood, count := range counts {
		values = append(values, MoodCount{Mood: mood, Count: count})
	}
	sort.SliceStable(values, func(i, j int) bool {
		if values[i].Count == values[j].Count {
			return values[i].Mood < values[j].Mood
		}
		return values[i].Count > values[j].Count
	})
	if len(values) > limit {
		values = values[:limit]
	}
	return values
}

func normalizeUserID(userID string) string {
	if strings.TrimSpace(userID) == "" {
		return analytics.DefaultUserID
	}
	return strings.TrimSpace(userID)
}

func normalizeMediaType(mediaType string) string {
	return strings.ToLower(strings.TrimSpace(mediaType))
}
