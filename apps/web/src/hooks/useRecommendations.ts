import { useQuery } from "@tanstack/react-query";
import { getTodayRecommendations } from "../services/api";

export function useRecommendations() {
  return useQuery({
    queryKey: ["recommendations", "today"],
    queryFn: getTodayRecommendations
  });
}
