package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"watchpilot/internal/features/shows/domain"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(&domain.Show{})
}

func (r *Repository) UpsertMany(shows []domain.Show) error {
	if len(shows) == 0 {
		return nil
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "plex_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"title",
			"year",
			"summary",
			"genres",
			"rating",
			"watched",
			"added_at",
			"poster_url",
			"season_count",
			"episode_count",
			"watched_episode_count",
			"unwatched_episode_count",
			"updated_at",
		}),
	}).Create(&shows).Error
}

func (r *Repository) List() ([]domain.Show, error) {
	var shows []domain.Show
	err := r.db.Order("added_at DESC, title ASC").Find(&shows).Error
	return shows, err
}
