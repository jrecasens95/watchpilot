package repository

import (
	"errors"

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
	return r.db.AutoMigrate(&domain.Show{}, &domain.ShowEpisode{})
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
			"watched_episodes",
			"total_episodes",
			"unwatched_episodes",
			"added_at",
			"poster_url",
			"season_count",
			"episode_count",
			"average_episode_duration",
			"last_watched_at",
			"status",
			"updated_at",
		}),
	}).Create(&shows).Error
}

func (r *Repository) UpsertEpisodes(episodes []domain.ShowEpisode) error {
	if len(episodes) == 0 {
		return nil
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "plex_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"show_id",
			"season_number",
			"episode_number",
			"title",
			"summary",
			"duration",
			"watched",
			"watched_at",
			"added_at",
			"updated_at",
		}),
	}).Create(&episodes).Error
}

func (r *Repository) UpsertShowsWithEpisodes(shows []domain.Show, episodesByShowPlexID map[string][]domain.ShowEpisode) error {
	if len(shows) == 0 {
		return nil
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		repository := &Repository{db: tx}
		if err := repository.UpsertMany(shows); err != nil {
			return err
		}

		plexIDs := make([]string, 0, len(shows))
		for _, show := range shows {
			plexIDs = append(plexIDs, show.PlexID)
		}

		var persisted []domain.Show
		if err := tx.Where("plex_id IN ?", plexIDs).Find(&persisted).Error; err != nil {
			return err
		}

		showIDByPlexID := make(map[string]uint, len(persisted))
		for _, show := range persisted {
			showIDByPlexID[show.PlexID] = show.ID
		}

		episodes := []domain.ShowEpisode{}
		for plexID, items := range episodesByShowPlexID {
			showID := showIDByPlexID[plexID]
			if showID == 0 {
				continue
			}
			for _, episode := range items {
				episode.ShowID = showID
				episodes = append(episodes, episode)
			}
		}

		return repository.UpsertEpisodes(episodes)
	})
}

func (r *Repository) List() ([]domain.Show, error) {
	var shows []domain.Show
	err := r.db.Order("added_at DESC, title ASC").Find(&shows).Error
	return shows, err
}

func (r *Repository) Get(id uint) (domain.Show, error) {
	var show domain.Show
	err := r.db.First(&show, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Show{}, err
	}

	return show, err
}

func (r *Repository) Episodes(showID uint) ([]domain.ShowEpisode, error) {
	var episodes []domain.ShowEpisode
	err := r.db.
		Where("show_id = ?", showID).
		Order("season_number ASC, episode_number ASC, added_at ASC").
		Find(&episodes).Error

	return episodes, err
}

func (r *Repository) NextEpisode(showID uint) (*domain.ShowEpisode, error) {
	var episode domain.ShowEpisode
	err := r.db.
		Where("show_id = ? AND watched = ?", showID, false).
		Order("season_number ASC, episode_number ASC, added_at ASC").
		First(&episode).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	return &episode, err
}
