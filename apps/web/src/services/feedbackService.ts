import { api } from "./api";

export type RecommendationFeedbackAction =
  | "want_to_watch"
  | "not_now"
  | "already_watched"
  | "hide"
  | "like"
  | "dislike";

export type RecommendationFeedbackPayload = {
  mediaId: number;
  mediaType: "movie" | "show";
  action: RecommendationFeedbackAction;
  reason?: string;
  context?: string;
  mood?: string;
};

export type GenreCount = {
  genre: string;
  count: number;
};

export type MoodCount = {
  mood: string;
  count: number;
};

export type RecentFeedback = {
  id: number;
  mediaId: number;
  mediaType: "movie" | "show";
  title?: string;
  action: RecommendationFeedbackAction;
  reason?: string;
  context?: string;
  mood?: string;
  createdAt: string;
};

export type FeedbackStats = {
  totalLikes: number;
  totalDislikes: number;
  hiddenCount: number;
  mostLikedGenres: GenreCount[];
  mostDislikedGenres: GenreCount[];
  commonMoods: MoodCount[];
  recentFeedback: RecentFeedback[];
};

export async function sendRecommendationFeedback(payload: RecommendationFeedbackPayload) {
  const { data } = await api.post<{ duplicate: boolean; feedback: RecentFeedback }>("/recommendations/feedback", payload);
  return data;
}

export async function getFeedbackStats() {
  const { data } = await api.get<FeedbackStats>("/recommendations/feedback/stats");
  return data;
}
