package domain

import (
	"time"

	moviedomain "watchpilot/internal/features/movies/domain"
)

type Show struct {
	ID                     uint                   `json:"id" gorm:"primaryKey"`
	PlexID                 string                 `json:"plexId" gorm:"uniqueIndex;not null"`
	Title                  string                 `json:"title" gorm:"not null"`
	Year                   int                    `json:"year"`
	Summary                string                 `json:"summary"`
	Genres                 moviedomain.StringList `json:"genres" gorm:"type:jsonb;not null;default:'[]'"`
	Rating                 float64                `json:"rating"`
	Watched                bool                   `json:"watched" gorm:"not null;default:false"`
	WatchedEpisodes        int                    `json:"watchedEpisodes"`
	TotalEpisodes          int                    `json:"totalEpisodes"`
	UnwatchedEpisodes      int                    `json:"unwatchedEpisodes"`
	SeasonCount            int                    `json:"seasonCount"`
	EpisodeCount           int                    `json:"episodeCount"`
	AverageEpisodeDuration int                    `json:"averageEpisodeDuration"`
	LastWatchedAt          *time.Time             `json:"lastWatchedAt"`
	AddedAt                time.Time              `json:"addedAt"`
	PosterURL              string                 `json:"posterUrl"`
	Status                 string                 `json:"status" gorm:"index;not null;default:'not_started'"`
	CreatedAt              time.Time              `json:"createdAt"`
	UpdatedAt              time.Time              `json:"updatedAt"`
}

type ShowEpisode struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	ShowID        uint       `json:"showId" gorm:"index;not null"`
	PlexID        string     `json:"plexId" gorm:"uniqueIndex;not null"`
	SeasonNumber  int        `json:"seasonNumber" gorm:"index"`
	EpisodeNumber int        `json:"episodeNumber" gorm:"index"`
	Title         string     `json:"title" gorm:"not null"`
	Summary       string     `json:"summary"`
	Duration      int        `json:"duration"`
	Watched       bool       `json:"watched" gorm:"index;not null;default:false"`
	WatchedAt     *time.Time `json:"watchedAt"`
	AddedAt       time.Time  `json:"addedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

func (ShowEpisode) TableName() string {
	return "show_episodes"
}

const (
	StatusNotStarted = "not_started"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
	StatusAbandoned  = "abandoned"
)
