import axios from "axios";
import type { HealthResponse, Library, Movie, Show, SyncMoviesResponse, SyncShowsResponse } from "../types";

const API_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

export const api = axios.create({
  baseURL: API_URL,
  timeout: 12000
});

export async function getHealth() {
  const { data } = await api.get<HealthResponse>("/health");
  return data;
}

export async function getMovies() {
  const { data } = await api.get<Movie[]>("/movies");
  return data;
}

export async function getShows() {
  const { data } = await api.get<Show[]>("/shows");
  return data;
}

export async function getTodayRecommendations() {
  const { data } = await api.get<Movie[]>("/recommendations/today");
  return data;
}

export async function getPlexLibraries() {
  const { data } = await api.get<Library[]>("/plex/libraries");
  return data;
}

export async function syncMovies(sectionId: string) {
  const { data } = await api.post<SyncMoviesResponse>(`/sync/movies/${sectionId}`);
  return data;
}

export async function syncShows(sectionId: string) {
  const { data } = await api.post<SyncShowsResponse>(`/sync/shows/${sectionId}`);
  return data;
}
