import { Clock, Star } from "lucide-react";
import type { Movie } from "../types";
import { useI18n } from "../i18n";
import { formatDuration } from "../services/formatters";
import { MoviePoster } from "./MoviePoster";

type MovieCardProps = {
  movie: Movie;
  compact?: boolean;
};

export function MovieCard({ movie, compact = false }: MovieCardProps) {
  const { t } = useI18n();

  return (
    <article className="overflow-hidden rounded-lg border border-slate-800 bg-slate-900/80 shadow-xl shadow-black/10">
      <MoviePoster src={movie.posterUrl} title={movie.title} className="aspect-[2/3] w-full" />
      <div className="space-y-3 p-4">
        <div>
          <h3 className="line-clamp-2 text-base font-semibold text-white">{movie.title}</h3>
          <p className="mt-1 text-sm text-slate-400">{movie.year || t("common.noYear")}</p>
        </div>
        <div className="flex flex-wrap gap-2 text-sm text-slate-300">
          <span className="inline-flex items-center gap-1 rounded-md bg-amber-400/10 px-2 py-1 text-amber-200">
            <Star className="h-4 w-4" />
            {movie.rating ? movie.rating.toFixed(1) : t("common.na")}
          </span>
          <span className="inline-flex items-center gap-1 rounded-md bg-slate-800 px-2 py-1">
            <Clock className="h-4 w-4" />
            {formatDuration(movie.duration)}
          </span>
        </div>
        {!compact && movie.genres.length > 0 ? (
          <div className="flex flex-wrap gap-1.5">
            {movie.genres.slice(0, 3).map((genre) => (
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
