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
  addedAt: string;
  posterUrl: string;
  seasonCount: number;
  episodeCount: number;
  watchedEpisodeCount: number;
  unwatchedEpisodeCount: number;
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
};
