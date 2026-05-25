import { useMutation, useQueryClient } from "@tanstack/react-query";
import { syncMovies } from "../services/api";

export function useSyncMovies() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: syncMovies,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["movies"] });
      void queryClient.invalidateQueries({ queryKey: ["recommendations"] });
    }
  });
}
