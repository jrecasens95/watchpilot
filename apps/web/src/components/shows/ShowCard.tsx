import { Calendar, Clock, ListVideo, Star } from "lucide-react";
import type { Show } from "../../types";
import { formatDuration } from "../../services/formatters";
import { MoviePoster } from "../MoviePoster";
import { ShowProgressBar } from "./ShowProgressBar";

type ShowCardProps = {
  show: Show;
};

const statusLabel: Record<Show["status"], string> = {
  not_started: "No empezada",
  in_progress: "En curso",
  completed: "Completada",
  abandoned: "Abandonada"
};

export function ShowCard({ show }: ShowCardProps) {
  return (
    <article className="overflow-hidden rounded-lg border border-slate-800 bg-slate-900/80 shadow-xl shadow-black/10">
      <MoviePoster src={show.posterUrl} title={show.title} className="aspect-[2/3] w-full" />
      <div className="space-y-3 p-4">
        <div>
          <div className="flex items-start justify-between gap-2">
            <h3 className="line-clamp-2 text-base font-semibold text-white">{show.title}</h3>
            <span className="shrink-0 rounded-md bg-slate-800 px-2 py-1 text-xs text-slate-200">
              {statusLabel[show.status] ?? show.status}
            </span>
          </div>
          <p className="mt-1 text-sm text-slate-400">{show.year || "Sin año"}</p>
        </div>
        <div className="flex flex-wrap gap-2 text-sm text-slate-300">
          <span className="inline-flex items-center gap-1 rounded-md bg-amber-400/10 px-2 py-1 text-amber-200">
            <Star className="h-4 w-4" />
            {show.rating ? show.rating.toFixed(1) : "N/A"}
          </span>
          <span className="inline-flex items-center gap-1 rounded-md bg-slate-800 px-2 py-1">
            <Calendar className="h-4 w-4" />
            {show.seasonCount || 0} temp.
          </span>
          <span className="inline-flex items-center gap-1 rounded-md bg-slate-800 px-2 py-1">
            <ListVideo className="h-4 w-4" />
            {show.unwatchedEpisodes || 0} pendientes
          </span>
          {show.averageEpisodeDuration ? (
            <span className="inline-flex items-center gap-1 rounded-md bg-slate-800 px-2 py-1">
              <Clock className="h-4 w-4" />
              {formatDuration(show.averageEpisodeDuration)}
            </span>
          ) : null}
        </div>
        <ShowProgressBar watched={show.watchedEpisodes || 0} total={show.totalEpisodes || show.episodeCount || 0} />
        {show.genres.length > 0 ? (
          <div className="flex flex-wrap gap-1.5">
            {show.genres.slice(0, 3).map((genre) => (
              <span key={genre} className="rounded-md bg-cyan-400/10 px-2 py-1 text-xs text-cyan-200">
                {genre}
              </span>
            ))}
          </div>
        ) : null}
      </div>
    </article>
  );
}
