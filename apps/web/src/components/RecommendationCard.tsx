import { CheckCircle2, Clock, RefreshCw, Star } from "lucide-react";
import type { Movie } from "../types";
import { useI18n } from "../i18n";
import { formatDuration } from "../services/formatters";
import { MoviePoster } from "./MoviePoster";

type RecommendationCardProps = {
  movie: Movie;
  selected?: boolean;
  onPick: () => void;
  onRefresh: () => void;
};

export function RecommendationCard({ movie, selected, onPick, onRefresh }: RecommendationCardProps) {
  const { t } = useI18n();

  return (
    <article className="grid overflow-hidden rounded-lg border border-slate-800 bg-slate-900/80 shadow-xl shadow-black/20 md:grid-cols-[180px_1fr]">
      <MoviePoster src={movie.posterUrl} title={movie.title} className="h-full min-h-72 w-full" />
      <div className="flex flex-col gap-4 p-5">
        <div>
          <div className="flex flex-wrap items-center gap-2 text-sm text-slate-400">
            <span>{movie.year || t("common.noYear")}</span>
            <span className="h-1 w-1 rounded-full bg-slate-600" />
            <span className="inline-flex items-center gap-1">
              <Clock className="h-4 w-4" />
              {formatDuration(movie.duration)}
            </span>
            <span className="h-1 w-1 rounded-full bg-slate-600" />
            <span className="inline-flex items-center gap-1 text-amber-200">
              <Star className="h-4 w-4" />
              {movie.rating ? movie.rating.toFixed(1) : t("common.na")}
            </span>
          </div>
          <h2 className="mt-2 text-2xl font-semibold text-white">{movie.title}</h2>
        </div>
        <div className="flex flex-wrap gap-2">
          {movie.genres.map((genre) => (
            <span key={genre} className="rounded-md bg-cyan-400/10 px-2 py-1 text-xs text-cyan-200">
              {genre}
            </span>
          ))}
        </div>
        <p className="line-clamp-5 text-sm leading-6 text-slate-300">{movie.summary || t("common.noSummary")}</p>
        <div className="mt-auto flex flex-wrap gap-3">
          <button className="primary-button" type="button" onClick={onPick}>
            <CheckCircle2 className="h-4 w-4" />
            {selected ? t("recommendations.picked") : t("recommendations.pick")}
          </button>
          <button className="secondary-button" type="button" onClick={onRefresh}>
            <RefreshCw className="h-4 w-4" />
            {t("recommendations.refresh")}
          </button>
        </div>
      </div>
    </article>
  );
}
