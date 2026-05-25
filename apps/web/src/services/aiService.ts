import { AxiosError } from "axios";
import { api } from "./api";

export type AiRecommendationPayload = {
  mood?: string;
  maxDuration?: number;
  contentType?: "movie" | "show" | "any";
  context?: string;
  avoid?: string[];
  genres?: string[];
};

export type AiStatus = {
  available: boolean;
  url?: string;
  model?: string;
  models?: string[];
  error?: string;
};

export type AiRecommendation = {
  movieId: number;
  title: string;
  year: number;
  reason: string;
  confidence: "high" | "medium" | "low";
};

export type AiRecommendationResponse = {
  message: string;
  recommendations: AiRecommendation[];
};

export async function getAiStatus() {
  try {
    const { data } = await api.get<AiStatus>("/ai/status");
    return data;
  } catch (error) {
    if (error instanceof AxiosError && error.response?.data) {
      return error.response.data as AiStatus;
    }

    throw error;
  }
}

export async function askAiRecommendation(payload: AiRecommendationPayload) {
  const { data } = await api.post<AiRecommendationResponse>("/ai/recommend", payload);
  return data;
}
