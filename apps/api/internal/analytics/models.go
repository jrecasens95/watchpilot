package analytics

import (
	"time"

	moviedomain "watchpilot/internal/features/movies/domain"
)

const DefaultUserID = "default"

type WatchSession struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	UserID          string    `json:"userId" gorm:"index;index:idx_watch_session_unique,unique;not null;default:'default'"`
	PlexRatingKey   string    `json:"plexRatingKey" gorm:"index:idx_watch_session_unique,unique;not null"`
	Title           string    `json:"title" gorm:"not null"`
	WatchedAt       time.Time `json:"watchedAt" gorm:"index:idx_watch_session_unique,unique;index;not null"`
	Duration        int       `json:"duration"`
	WatchedDuration int       `json:"watchedDuration"`
	Completed       bool      `json:"completed" gorm:"not null;default:false"`
	DeviceName      string    `json:"deviceName"`
	MediaType       string    `json:"mediaType" gorm:"index"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type UserPreference struct {
	ID                 uint                   `json:"id" gorm:"primaryKey"`
	UserID             string                 `json:"userId" gorm:"uniqueIndex;not null;default:'default'"`
	FavoriteGenres     moviedomain.StringList `json:"favoriteGenres" gorm:"type:jsonb;not null;default:'[]'"`
	FavoriteActors     moviedomain.StringList `json:"favoriteActors" gorm:"type:jsonb;not null;default:'[]'"`
	PreferredDuration  int                    `json:"preferredDuration"`
	PreferredWatchTime int                    `json:"preferredWatchTime"`
	BingeWatcher       bool                   `json:"bingeWatcher" gorm:"not null;default:false"`
	CreatedAt          time.Time              `json:"createdAt"`
	UpdatedAt          time.Time              `json:"updatedAt"`
}

type RecommendationHistory struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	UserID        string    `json:"userId" gorm:"index;not null;default:'default'"`
	MovieID       uint      `json:"movieId" gorm:"index;not null"`
	RecommendedAt time.Time `json:"recommendedAt" gorm:"index;not null"`
	Clicked       bool      `json:"clicked" gorm:"not null;default:false"`
	Watched       bool      `json:"watched" gorm:"not null;default:false"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type Profile struct {
	UserID                   string                 `json:"userId"`
	FavoriteGenres           moviedomain.StringList `json:"favoriteGenres"`
	FavoriteActors           moviedomain.StringList `json:"favoriteActors"`
	FavoriteDirectors        moviedomain.StringList `json:"favoriteDirectors"`
	PreferredDuration        int                    `json:"preferredDuration"`
	PreferredWatchTime       int                    `json:"preferredWatchTime"`
	PreferredWeekdays        []string               `json:"preferredWeekdays"`
	BingeWatcher             bool                   `json:"bingeWatcher"`
	CompletionRate           float64                `json:"completionRate"`
	AbandonedSeries          []string               `json:"abandonedSeries"`
	RecurringActorsDirectors moviedomain.StringList `json:"recurringActorsDirectors"`
	WatchSessionCount        int                    `json:"watchSessionCount"`
	LastSyncedFromTautulli   *time.Time             `json:"lastSyncedFromTautulli,omitempty"`
	SemanticSimilarityReady  bool                   `json:"semanticSimilarityReady"`
	VectorSearchReady        bool                   `json:"vectorSearchReady"`
	EmbeddingProvider        string                 `json:"embeddingProvider"`
}

type Stats struct {
	TotalSessions       int            `json:"totalSessions"`
	CompletedSessions   int            `json:"completedSessions"`
	CompletionRate      float64        `json:"completionRate"`
	AverageDuration     int            `json:"averageDuration"`
	AverageWatched      int            `json:"averageWatchedDuration"`
	FavoriteHours       []int          `json:"favoriteHours"`
	FavoriteWeekdays    []string       `json:"favoriteWeekdays"`
	MediaTypeBreakdown  map[string]int `json:"mediaTypeBreakdown"`
	DeviceBreakdown     map[string]int `json:"deviceBreakdown"`
	AbandonedSeries     []string       `json:"abandonedSeries"`
	BingeWatcher        bool           `json:"bingeWatcher"`
	RecentlyWatchedSize int            `json:"recentlyWatchedSize"`
}
