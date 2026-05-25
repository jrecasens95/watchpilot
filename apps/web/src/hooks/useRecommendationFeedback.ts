import { useMutation, useQueryClient } from "@tanstack/react-query";
import { sendRecommendationFeedback, type RecommendationFeedbackPayload } from "../services/feedbackService";

export function useRecommendationFeedback() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (payload: RecommendationFeedbackPayload) => sendRecommendationFeedback(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["recommendations"] });
      void queryClient.invalidateQueries({ queryKey: ["aiRecommendations"] });
      void queryClient.invalidateQueries({ queryKey: ["feedbackStats"] });
    }
  });
}
