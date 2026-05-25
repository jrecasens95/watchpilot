import { useQuery } from "@tanstack/react-query";
import { getPlexLibraries } from "../services/api";

export function usePlexLibraries() {
  return useQuery({
    queryKey: ["plex", "libraries"],
    queryFn: getPlexLibraries,
    retry: 1
  });
}
