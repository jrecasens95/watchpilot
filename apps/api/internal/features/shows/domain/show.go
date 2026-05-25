package domain

import (
	"time"

	moviedomain "watchpilot/internal/features/movies/domain"
)

type Show struct {
	ID                    uint                   `json:"id" gorm:"primaryKey"`
	PlexID                string                 `json:"plexId" gorm:"uniqueIndex;not null"`
	Title                 string                 `json:"title" gorm:"not null"`
	Year                  int                    `json:"year"`
	Summary               string                 `json:"summary"`
	Genres                moviedomain.StringList `json:"genres" gorm:"type:jsonb;not null;default:'[]'"`
	Rating                float64                `json:"rating"`
	Watched               bool                   `json:"watched" gorm:"not null;default:false"`
	AddedAt               time.Time              `json:"addedAt"`
	PosterURL             string                 `json:"posterUrl"`
	SeasonCount           int                    `json:"seasonCount"`
	EpisodeCount          int                    `json:"episodeCount"`
	WatchedEpisodeCount   int                    `json:"watchedEpisodeCount"`
	UnwatchedEpisodeCount int                    `json:"unwatchedEpisodeCount"`
	CreatedAt             time.Time              `json:"createdAt"`
	UpdatedAt             time.Time              `json:"updatedAt"`
}
