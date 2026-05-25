export type Movie = {
  id: number;
  plexId: string;
  title: string;
  year: number;
  summary: string;
  duration: number;
  genres: string[];
  rating: number;
  watched: boolean;
  addedAt: string;
  posterUrl: string;
};

export type Show = {
  id: number;
  plexId: string;
  title: string;
  year: number;
  summary: string;
  genres: string[];
  rating: number;
  watched: boolean;
  watchedEpisodes: number;
  totalEpisodes: number;
  unwatchedEpisodes: number;
  addedAt: string;
  lastWatchedAt?: string | null;
  posterUrl: string;
  seasonCount: number;
  episodeCount: number;
  averageEpisodeDuration: number;
  status: "not_started" | "in_progress" | "completed" | "abandoned";
};

export type ShowEpisode = {
  id: number;
  showId: number;
  plexId: string;
  seasonNumber: number;
  episodeNumber: number;
  title: string;
  summary: string;
  duration: number;
  watched: boolean;
  watchedAt?: string | null;
  addedAt: string;
};

export type ShowRecommendation = {
  id: number;
  title: string;
  year: number;
  status: Show["status"];
  score: number;
  confidence: "high" | "medium" | "low";
  nextEpisode?: {
    seasonNumber: number;
    episodeNumber: number;
    title: string;
    duration: number;
  };
  progress: {
    watchedEpisodes: number;
    totalEpisodes: number;
    unwatchedEpisodes: number;
    percentage: number;
  };
  reasons: string[];
};

export type ShowRecommendationsResponse = {
  message?: string;
  recommendations: ShowRecommendation[];
};

export type Library = {
  id: string;
  title: string;
  type: string;
};

export type HealthResponse = {
  status: string;
};

export type SyncMoviesResponse = {
  synced: number;
};

export type SyncShowsResponse = {
  synced: number;
  episodes?: number;
};
