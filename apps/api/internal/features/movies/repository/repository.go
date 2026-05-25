package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"watchpilot/internal/features/movies/domain"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(&domain.Movie{})
}

func (r *Repository) UpsertMany(movies []domain.Movie) error {
	if len(movies) == 0 {
		return nil
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "plex_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"title",
			"year",
			"summary",
			"duration",
			"genres",
			"actors",
			"directors",
			"rating",
			"watched",
			"added_at",
			"poster_url",
			"updated_at",
		}),
	}).Create(&movies).Error
}

func (r *Repository) List() ([]domain.Movie, error) {
	var movies []domain.Movie
	err := r.db.Order("added_at DESC, title ASC").Find(&movies).Error
	return movies, err
}

func (r *Repository) TodayRecommendations(limit int) ([]domain.Movie, error) {
	var movies []domain.Movie
	err := r.db.
		Where("watched = ?", false).
		Order("CASE WHEN duration > 0 AND duration < 7200000 THEN 0 ELSE 1 END ASC").
		Order("rating DESC").
		Order("added_at ASC").
		Limit(limit).
		Find(&movies).Error

	return movies, err
}
