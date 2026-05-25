package analytics

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(&WatchSession{}, &UserPreference{}, &RecommendationHistory{})
}

func (r *Repository) UpsertWatchSessions(sessions []WatchSession) error {
	if len(sessions) == 0 {
		return nil
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "plex_rating_key"}, {Name: "watched_at"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"user_id",
			"title",
			"duration",
			"watched_duration",
			"completed",
			"device_name",
			"media_type",
			"updated_at",
		}),
	}).Create(&sessions).Error
}

func (r *Repository) ListWatchSessions(userID string) ([]WatchSession, error) {
	var sessions []WatchSession
	err := r.db.
		Where("user_id = ?", normalizeUserID(userID)).
		Order("watched_at DESC").
		Find(&sessions).Error

	return sessions, err
}

func (r *Repository) RecentWatchSessions(userID string, limit int) ([]WatchSession, error) {
	var sessions []WatchSession
	err := r.db.
		Where("user_id = ?", normalizeUserID(userID)).
		Order("watched_at DESC").
		Limit(limit).
		Find(&sessions).Error

	return sessions, err
}

func (r *Repository) SavePreference(preference UserPreference) error {
	preference.UserID = normalizeUserID(preference.UserID)
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"favorite_genres",
			"favorite_actors",
			"preferred_duration",
			"preferred_watch_time",
			"binge_watcher",
			"updated_at",
		}),
	}).Create(&preference).Error
}

func (r *Repository) LatestRecommendation(userID string, movieID uint) (*RecommendationHistory, error) {
	var history []RecommendationHistory
	err := r.db.
		Where("user_id = ? AND movie_id = ?", normalizeUserID(userID), movieID).
		Order("recommended_at DESC").
		Limit(1).
		Find(&history).Error
	if err != nil {
		return nil, err
	}
	if len(history) == 0 {
		return nil, nil
	}

	return &history[0], nil
}

func (r *Repository) RecordRecommendations(userID string, movieIDs []uint, recommendedAt time.Time) error {
	if len(movieIDs) == 0 {
		return nil
	}

	history := make([]RecommendationHistory, 0, len(movieIDs))
	for _, movieID := range movieIDs {
		history = append(history, RecommendationHistory{
			UserID:        normalizeUserID(userID),
			MovieID:       movieID,
			RecommendedAt: recommendedAt,
		})
	}

	return r.db.Create(&history).Error
}

func normalizeUserID(userID string) string {
	if userID == "" {
		return DefaultUserID
	}

	return userID
}
