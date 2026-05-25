import { PlayCircle } from "lucide-react";
import { formatDuration } from "../../services/formatters";

type NextEpisodeBadgeProps = {
  episode?: {
    seasonNumber: number;
    episodeNumber: number;
    title: string;
    duration: number;
  };
};

export function NextEpisodeBadge({ episode }: NextEpisodeBadgeProps) {
  if (!episode) {
    return null;
  }

  return (
    <div className="inline-flex max-w-full items-center gap-2 rounded-md border border-cyan-300/20 bg-cyan-300/10 px-2 py-1 text-xs text-cyan-100">
      <PlayCircle className="h-3.5 w-3.5 shrink-0" />
      <span className="truncate">
        S{episode.seasonNumber} E{episode.episodeNumber} · {episode.title || "Próximo episodio"} · {formatDuration(episode.duration)}
      </span>
    </div>
  );
}
