import { useQuery } from "@tanstack/react-query";
import { getShows } from "../services/api";

export function useShows() {
  return useQuery({
    queryKey: ["shows"],
    queryFn: getShows
  });
}
