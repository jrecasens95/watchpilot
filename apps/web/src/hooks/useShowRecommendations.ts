import { useQuery } from "@tanstack/react-query";
import { getShowRecommendations, type ShowRecommendationFilters } from "../services/showService";

export function useShowRecommendations(filters: ShowRecommendationFilters = {}) {
  return useQuery({
    queryKey: ["recommendations", "shows", filters],
    queryFn: () => getShowRecommendations(filters)
  });
}
