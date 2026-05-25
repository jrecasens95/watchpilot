import { api } from "./api";
import type { Show, ShowEpisode, ShowRecommendationsResponse } from "../types";

export type ShowRecommendationFilters = {
  mood?: string;
  maxEpisodeDuration?: number;
  status?: string;
  genres?: string[];
  limit?: number;
};

export async function getShows() {
  const { data } = await api.get<Show[]>("/shows");
  return data;
}

export async function getShow(id: number) {
  const { data } = await api.get<Show>(`/shows/${id}`);
  return data;
}

export async function getShowEpisodes(id: number) {
  const { data } = await api.get<ShowEpisode[]>(`/shows/${id}/episodes`);
  return data;
}

export async function getShowRecommendations(filters: ShowRecommendationFilters = {}) {
  const { data } = await api.get<ShowRecommendationsResponse>("/recommendations/shows", {
    params: {
      ...filters,
      genres: filters.genres?.join(",")
    }
  });
  return data;
}
