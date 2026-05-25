package analytics

import (
	"sort"
	"strings"
	"time"

	moviedomain "watchpilot/internal/features/movies/domain"
	showdomain "watchpilot/internal/features/shows/domain"
)

type MovieStore interface {
	List() ([]moviedomain.Movie, error)
}

type ShowStore interface {
	List() ([]showdomain.Show, error)
}

type TautulliSource interface {
	Configured() bool
	GetWatchHistory() ([]WatchSession, error)
	GetRecentlyWatched() ([]WatchSession, error)
}

type Service struct {
	repository *Repository
	movies     MovieStore
	shows      ShowStore
	tautulli   TautulliSource
	lastSync   *time.Time
}

func NewService(repository *Repository, movies MovieStore, shows ShowStore, tautulli TautulliSource) *Service {
	return &Service{
		repository: repository,
		movies:     movies,
		shows:      shows,
		tautulli:   tautulli,
	}
}

func (s *Service) SyncFromTautulli() error {
	if s.tautulli == nil || !s.tautulli.Configured() {
		return nil
	}

	history, err := s.tautulli.GetWatchHistory()
	if err != nil {
		return err
	}
	if err := s.repository.UpsertWatchSessions(history); err != nil {
		return err
	}

	now := time.Now().UTC()
	s.lastSync = &now
	return nil
}

func (s *Service) Profile(userID string) (Profile, error) {
	userID = normalizeUserID(userID)
	if err := s.SyncFromTautulli(); err != nil {
		return Profile{}, err
	}

	sessions, err := s.repository.ListWatchSessions(userID)
	if err != nil {
		return Profile{}, err
	}

	movies, err := s.movies.List()
	if err != nil {
		return Profile{}, err
	}
	shows, err := s.shows.List()
	if err != nil {
		return Profile{}, err
	}

	profile := buildProfile(userID, sessions, movies, shows, s.lastSync)
	_ = s.repository.SavePreference(UserPreference{
		UserID:             userID,
		FavoriteGenres:     profile.FavoriteGenres,
		FavoriteActors:     profile.FavoriteActors,
		PreferredDuration:  profile.PreferredDuration,
		PreferredWatchTime: profile.PreferredWatchTime,
		BingeWatcher:       profile.BingeWatcher,
	})

	return profile, nil
}

func (s *Service) Stats(userID string) (Stats, error) {
	userID = normalizeUserID(userID)
	if err := s.SyncFromTautulli(); err != nil {
		return Stats{}, err
	}

	sessions, err := s.repository.ListWatchSessions(userID)
	if err != nil {
		return Stats{}, err
	}

	recentlyWatchedSize := 0
	if s.tautulli != nil && s.tautulli.Configured() {
		recently, err := s.tautulli.GetRecentlyWatched()
		if err == nil {
			recentlyWatchedSize = len(recently)
		}
	}

	stats := buildStats(sessions)
	stats.RecentlyWatchedSize = recentlyWatchedSize
	return stats, nil
}

func (s *Service) LatestRecommendation(userID string, movieID uint) (*RecommendationHistory, error) {
	return s.repository.LatestRecommendation(userID, movieID)
}

func (s *Service) RecordRecommendations(userID string, movieIDs []uint, recommendedAt time.Time) error {
	return s.repository.RecordRecommendations(userID, movieIDs, recommendedAt)
}

func buildProfile(userID string, sessions []WatchSession, movies []moviedomain.Movie, shows []showdomain.Show, lastSync *time.Time) Profile {
	stats := buildStats(sessions)
	movieByPlexID := make(map[string]moviedomain.Movie, len(movies))
	for _, movie := range movies {
		movieByPlexID[movie.PlexID] = movie
	}

	genreCounts := map[string]int{}
	actorCounts := map[string]int{}
	directorCounts := map[string]int{}
	for _, session := range sessions {
		movie, ok := movieByPlexID[session.PlexRatingKey]
		if !ok {
			continue
		}
		addWeightedCounts(genreCounts, []string(movie.Genres), session.Completed)
		addWeightedCounts(actorCounts, []string(movie.Actors), session.Completed)
		addWeightedCounts(directorCounts, []string(movie.Directors), session.Completed)
	}

	actors := topKeys(actorCounts, 5)
	directors := topKeys(directorCounts, 5)
	recurring := append(moviedomain.StringList{}, actors...)
	recurring = append(recurring, directors...)

	return Profile{
		UserID:                   userID,
		FavoriteGenres:           topKeys(genreCounts, 5),
		FavoriteActors:           actors,
		FavoriteDirectors:        directors,
		PreferredDuration:        stats.AverageWatched,
		PreferredWatchTime:       firstIntValue(stats.FavoriteHours),
		PreferredWeekdays:        stats.FavoriteWeekdays,
		BingeWatcher:             stats.BingeWatcher,
		CompletionRate:           stats.CompletionRate,
		AbandonedSeries:          abandonedSeries(sessions, shows),
		RecurringActorsDirectors: recurring,
		WatchSessionCount:        len(sessions),
		LastSyncedFromTautulli:   lastSync,
		SemanticSimilarityReady:  false,
		VectorSearchReady:        false,
		EmbeddingProvider:        "ollama-ready",
	}
}

func buildStats(sessions []WatchSession) Stats {
	completed := 0
	durationSum := 0
	watchedSum := 0
	hourCounts := map[int]int{}
	weekdayCounts := map[string]int{}
	mediaTypeBreakdown := map[string]int{}
	deviceBreakdown := map[string]int{}
	completedByDay := map[string]int{}

	for _, session := range sessions {
		if session.Completed {
			completed++
			completedByDay[session.WatchedAt.Format("2006-01-02")]++
		}
		durationSum += session.Duration
		watchedSum += session.WatchedDuration
		hourCounts[session.WatchedAt.Hour()]++
		weekdayCounts[session.WatchedAt.Weekday().String()]++
		mediaTypeBreakdown[valueOrUnknown(session.MediaType)]++
		deviceBreakdown[valueOrUnknown(session.DeviceName)]++
	}

	total := len(sessions)
	return Stats{
		TotalSessions:      total,
		CompletedSessions:  completed,
		CompletionRate:     percent(completed, total),
		AverageDuration:    average(durationSum, total),
		AverageWatched:     average(watchedSum, total),
		FavoriteHours:      topIntKeys(hourCounts, 3),
		FavoriteWeekdays:   topStringKeys(weekdayCounts, 3),
		MediaTypeBreakdown: mediaTypeBreakdown,
		DeviceBreakdown:    deviceBreakdown,
		BingeWatcher:       hasBingeDay(completedByDay),
	}
}

func abandonedSeries(sessions []WatchSession, shows []showdomain.Show) []string {
	sessionByTitle := map[string]int{}
	for _, session := range sessions {
		if strings.EqualFold(session.MediaType, "episode") && !session.Completed {
			sessionByTitle[strings.ToLower(session.Title)]++
		}
	}

	names := []string{}
	for _, show := range shows {
		key := strings.ToLower(show.Title)
		if show.UnwatchedEpisodeCount > 0 && sessionByTitle[key] > 0 {
			names = append(names, show.Title)
		}
	}

	sort.Strings(names)
	if len(names) > 10 {
		return names[:10]
	}

	return names
}

func addWeightedCounts(counts map[string]int, values []string, completed bool) {
	weight := 1
	if completed {
		weight = 2
	}
	for _, value := range values {
		clean := strings.TrimSpace(value)
		if clean != "" {
			counts[clean] += weight
		}
	}
}

func topKeys(counts map[string]int, limit int) moviedomain.StringList {
	return moviedomain.StringList(topStringKeys(counts, limit))
}

func topStringKeys(counts map[string]int, limit int) []string {
	type scored struct {
		key   string
		count int
	}
	values := make([]scored, 0, len(counts))
	for key, count := range counts {
		values = append(values, scored{key: key, count: count})
	}
	sort.SliceStable(values, func(i, j int) bool {
		if values[i].count == values[j].count {
			return values[i].key < values[j].key
		}
		return values[i].count > values[j].count
	})

	result := make([]string, 0, min(limit, len(values)))
	for i := 0; i < len(values) && i < limit; i++ {
		result = append(result, values[i].key)
	}

	return result
}

func topIntKeys(counts map[int]int, limit int) []int {
	type scored struct {
		key   int
		count int
	}
	values := make([]scored, 0, len(counts))
	for key, count := range counts {
		values = append(values, scored{key: key, count: count})
	}
	sort.SliceStable(values, func(i, j int) bool {
		if values[i].count == values[j].count {
			return values[i].key < values[j].key
		}
		return values[i].count > values[j].count
	})

	result := make([]int, 0, min(limit, len(values)))
	for i := 0; i < len(values) && i < limit; i++ {
		result = append(result, values[i].key)
	}

	return result
}

func percent(part int, total int) float64 {
	if total == 0 {
		return 0
	}

	return float64(part) / float64(total) * 100
}

func average(sum int, total int) int {
	if total == 0 {
		return 0
	}

	return sum / total
}

func hasBingeDay(completedByDay map[string]int) bool {
	for _, count := range completedByDay {
		if count >= 3 {
			return true
		}
	}

	return false
}

func firstIntValue(values []int) int {
	if len(values) == 0 {
		return 0
	}

	return values[0]
}

func valueOrUnknown(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}

	return value
}
