import { useMutation, useQueryClient } from "@tanstack/react-query";
import { syncShows } from "../services/api";

export function useSyncShows() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: syncShows,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["shows"] });
    }
  });
}
