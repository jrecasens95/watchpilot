import { Check, CheckCircle2, Clock, EyeOff, Star, ThumbsDown, ThumbsUp } from "lucide-react";
import { formatDuration } from "../../services/formatters";
import type { AiRecommendation } from "../../services/aiService";
import type { RecommendationFeedbackAction } from "../../services/feedbackService";
import type { Movie, Show } from "../../types";
import { MoviePoster } from "../MoviePoster";
import { NextEpisodeBadge } from "../shows/NextEpisodeBadge";
import { ShowProgressBar } from "../shows/ShowProgressBar";

type AiRecommendationCardProps = {
  recommendation: AiRecommendation;
  movie?: Movie;
  show?: Show;
  selected?: boolean;
  hidden?: boolean;
  pendingAction?: RecommendationFeedbackAction;
  sentAction?: RecommendationFeedbackAction;
  onFeedback: (action: RecommendationFeedbackAction) => void;
};

const confidenceLabel: Record<AiRecommendation["confidence"], string> = {
  high: "Alta",
  medium: "Media",
  low: "Baja"
};

const statusLabel: Record<Show["status"], string> = {
  not_started: "No empezada",
  in_progress: "En curso",
  completed: "Completada",
  abandoned: "Abandonada"
};

const feedbackButtons: Array<{
  action: RecommendationFeedbackAction;
  label: string;
  Icon: typeof CheckCircle2;
  tone: string;
}> = [
  { action: "want_to_watch", label: "La veo", Icon: CheckCircle2, tone: "border-cyan-300/30 text-cyan-100 hover:bg-cyan-300/10" },
  { action: "not_now", label: "No ahora", Icon: Clock, tone: "border-slate-700 text-slate-200 hover:bg-slate-800" },
  { action: "already_watched", label: "Ya la vi", Icon: Check, tone: "border-emerald-300/25 text-emerald-100 hover:bg-emerald-300/10" },
  { action: "like", label: "Me gusta", Icon: ThumbsUp, tone: "border-teal-300/25 text-teal-100 hover:bg-teal-300/10" },
  { action: "dislike", label: "No me gusta", Icon: ThumbsDown, tone: "border-rose-300/25 text-rose-100 hover:bg-rose-300/10" },
  { action: "hide", label: "Ocultar", Icon: EyeOff, tone: "border-slate-700 text-slate-300 hover:bg-slate-800" }
];

export function AiRecommendationCard({
  recommendation,
  movie,
  show,
  selected = false,
  hidden = false,
  pendingAction,
  sentAction,
  onFeedback
}: AiRecommendationCardProps) {
  if (hidden) {
    return null;
  }

  const title = movie?.title ?? show?.title ?? recommendation.title;
  const year = movie?.year ?? show?.year ?? recommendation.year;
  const genres = movie?.genres ?? show?.genres ?? [];
  const isShow = recommendation.mediaType === "show";

  return (
    <article className="grid overflow-hidden rounded-lg border border-slate-800 bg-slate-900/90 shadow-2xl shadow-black/20 md:grid-cols-[200px_1fr]">
      <MoviePoster src={movie?.posterUrl ?? show?.posterUrl} title={title} className="h-full min-h-80 w-full" />
      <div className="flex min-w-0 flex-col gap-4 p-5">
        <div className="space-y-2">
          <div className="flex flex-wrap items-center gap-2 text-sm text-slate-400">
            <span>{year || "Sin año"}</span>
            {movie?.duration ? (
              <>
                <span className="h-1 w-1 rounded-full bg-slate-600" />
                <span className="inline-flex items-center gap-1">
                  <Clock className="h-4 w-4" />
                  {formatDuration(movie.duration)}
                </span>
              </>
            ) : null}
            {isShow && show?.status ? (
              <>
                <span className="h-1 w-1 rounded-full bg-slate-600" />
                <span>{statusLabel[show.status] ?? show.status}</span>
              </>
            ) : null}
            {movie?.rating ? (
              <>
                <span className="h-1 w-1 rounded-full bg-slate-600" />
                <span className="inline-flex items-center gap-1 text-amber-200">
                  <Star className="h-4 w-4" />
                  {movie.rating.toFixed(1)}
                </span>
              </>
            ) : null}
          </div>
          <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
            <h2 className="text-2xl font-semibold leading-tight text-white">{title}</h2>
            <span className="w-fit rounded-md border border-cyan-300/20 bg-cyan-300/10 px-2 py-1 text-xs font-semibold text-cyan-100">
              Confianza {confidenceLabel[recommendation.confidence] ?? recommendation.confidence}
            </span>
          </div>
        </div>

        {genres.length > 0 ? (
          <div className="flex flex-wrap gap-2">
            {genres.slice(0, 5).map((genre) => (
              <span key={genre} className="rounded-md bg-slate-800 px-2 py-1 text-xs text-slate-200">
                {genre}
              </span>
            ))}
          </div>
        ) : null}

        <p className="text-sm leading-6 text-slate-300">{recommendation.reason}</p>

        {isShow && show ? (
          <div className="space-y-3 rounded-md border border-slate-800 bg-slate-950/40 p-3">
            <ShowProgressBar watched={show.watchedEpisodes || 0} total={show.totalEpisodes || show.episodeCount || 0} />
            <NextEpisodeBadge episode={recommendation.nextEpisode} />
            <p className="text-xs text-slate-400">
              {show.unwatchedEpisodes} pendientes · duración media {show.averageEpisodeDuration ? formatDuration(show.averageEpisodeDuration) : "N/A"}
            </p>
          </div>
        ) : null}

        <div className="mt-auto space-y-3">
          <div className="flex flex-wrap gap-2">
            {feedbackButtons.map(({ action, label, Icon, tone }) => {
              const isPending = pendingAction === action;
              const isSent = sentAction === action || (selected && action === "want_to_watch");

              return (
                <button
                  key={action}
                  className={`inline-flex min-h-9 items-center justify-center gap-2 rounded-md border px-3 py-1.5 text-xs font-semibold transition disabled:cursor-not-allowed disabled:opacity-60 ${tone} ${
                    isSent ? "bg-white/10" : "bg-slate-950/40"
                  }`}
                  type="button"
                  disabled={Boolean(pendingAction)}
                  onClick={() => onFeedback(action)}
                >
                  <Icon className="h-3.5 w-3.5" />
                  {isPending ? "Enviando" : label}
                </button>
              );
            })}
          </div>
          {sentAction ? (
            <p className="inline-flex items-center gap-2 text-xs font-medium text-emerald-200">
              <CheckCircle2 className="h-3.5 w-3.5" />
              Feedback guardado
            </p>
          ) : null}
        </div>
      </div>
    </article>
  );
}
