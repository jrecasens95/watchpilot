import { PlayCircle } from "lucide-react";
import { useI18n } from "../../i18n";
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
  const { t } = useI18n();

  if (!episode) {
    return null;
  }

  return (
    <div className="inline-flex max-w-full items-center gap-2 rounded-md border border-cyan-300/20 bg-cyan-300/10 px-2 py-1 text-xs text-cyan-100">
      <PlayCircle className="h-3.5 w-3.5 shrink-0" />
      <span className="truncate">
        S{episode.seasonNumber} E{episode.episodeNumber} · {episode.title || t("shows.nextEpisode")} · {formatDuration(episode.duration)}
      </span>
    </div>
  );
}
