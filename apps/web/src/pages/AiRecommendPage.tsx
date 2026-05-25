import { useMutation, useQuery } from "@tanstack/react-query";
import { AlertTriangle, Sparkles } from "lucide-react";
import { useMemo, useState } from "react";
import { AiPromptBox } from "../components/ai/AiPromptBox";
import { AiRecommendationCard } from "../components/ai/AiRecommendationCard";
import { AiStatusBadge } from "../components/ai/AiStatusBadge";
import { EmptyState } from "../components/StateMessage";
import { useRecommendationFeedback } from "../hooks/useRecommendationFeedback";
import { getMovies } from "../services/api";
import { askAiRecommendation, getAiStatus, type AiRecommendationPayload } from "../services/aiService";
import { getFeedbackStats, type RecommendationFeedbackAction } from "../services/feedbackService";
import { getShows } from "../services/showService";

type ContentType = NonNullable<AiRecommendationPayload["contentType"]>;

export function AiRecommendPage() {
  const [context, setContext] = useState("");
  const [mood, setMood] = useState("");
  const [maxDuration, setMaxDuration] = useState<number | undefined>();
  const [contentType, setContentType] = useState<ContentType>("movie");
  const [selectedMediaKey, setSelectedMediaKey] = useState<string | null>(null);
  const [hiddenMediaKeys, setHiddenMediaKeys] = useState<string[]>([]);
  const [sentFeedback, setSentFeedback] = useState<Record<string, RecommendationFeedbackAction>>({});

  const statusQuery = useQuery({
    queryKey: ["ai", "status"],
    queryFn: getAiStatus,
    retry: false
  });

  const moviesQuery = useQuery({
    queryKey: ["movies"],
    queryFn: getMovies
  });
  const showsQuery = useQuery({
    queryKey: ["shows"],
    queryFn: getShows
  });

  const feedbackStatsQuery = useQuery({
    queryKey: ["feedbackStats"],
    queryFn: getFeedbackStats
  });

  const feedbackMutation = useRecommendationFeedback();

  const recommendationMutation = useMutation({
    mutationKey: ["aiRecommendations"],
    mutationFn: askAiRecommendation,
    onSuccess: () => {
      setSelectedMediaKey(null);
      setHiddenMediaKeys([]);
      setSentFeedback({});
    }
  });

  const moviesById = useMemo(() => {
    return new Map((moviesQuery.data ?? []).map((movie) => [movie.id, movie]));
  }, [moviesQuery.data]);
  const showsById = useMemo(() => {
    return new Map((showsQuery.data ?? []).map((show) => [show.id, show]));
  }, [showsQuery.data]);

  const isAiUnavailable = statusQuery.isError || statusQuery.data?.available === false;
  const recommendations = recommendationMutation.data?.recommendations.slice(0, 3) ?? [];
  const visibleRecommendations = recommendations.filter((item) => !hiddenMediaKeys.includes(mediaKey(item)));

  function handleSubmit() {
    const payload: AiRecommendationPayload = {
      contentType,
      context: context.trim() || undefined,
      mood: mood || undefined,
      maxDuration
    };

    recommendationMutation.mutate(payload);
  }

  function handleFeedback(mediaId: number, mediaType: "movie" | "show", action: RecommendationFeedbackAction) {
    const key = `${mediaType}:${mediaId}`;
    feedbackMutation.mutate(
      {
        mediaId,
        mediaType,
        action,
        context: context.trim() || undefined,
        mood: mood || undefined
      },
      {
        onSuccess: () => {
          setSentFeedback((current) => ({ ...current, [key]: action }));
          if (action === "want_to_watch") {
            setSelectedMediaKey(key);
          }
          if (action === "hide") {
            setHiddenMediaKeys((current) => (current.includes(key) ? current : [...current, key]));
          }
        }
      }
    );
  }

  const pendingFeedback =
    feedbackMutation.isPending && feedbackMutation.variables
      ? {
          mediaId: feedbackMutation.variables.mediaId,
          action: feedbackMutation.variables.action
        }
      : null;

  return (
    <div className="mx-auto max-w-5xl space-y-8">
      <section className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div className="page-heading">
          <p className="eyebrow">WatchPilot AI</p>
          <h1>IA Recomienda</h1>
          <p className="max-w-2xl text-sm leading-6 text-slate-400">Qué ver hoy, sin abrir veinte pestañas.</p>
        </div>
        <AiStatusBadge status={statusQuery.data} isLoading={statusQuery.isLoading} isError={statusQuery.isError} />
      </section>

      {isAiUnavailable ? (
        <section className="rounded-lg border border-red-400/20 bg-red-400/10 p-5 text-red-100">
          <div className="flex gap-3">
            <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0" />
            <div>
              <h2 className="text-base font-semibold text-white">La IA local no está disponible. Revisa Ollama.</h2>
              {statusQuery.data?.error ? <p className="mt-1 text-sm text-red-100/80">{statusQuery.data.error}</p> : null}
            </div>
          </div>
        </section>
      ) : null}

      <AiPromptBox
        context={context}
        mood={mood}
        maxDuration={maxDuration}
        contentType={contentType}
        disabled={isAiUnavailable}
        isLoading={recommendationMutation.isPending}
        onContextChange={setContext}
        onMoodChange={(value) => {
          setMood(value);
          if (value && !context.trim()) {
            setContext(value);
          }
        }}
        onMaxDurationChange={setMaxDuration}
        onContentTypeChange={setContentType}
        onSubmit={handleSubmit}
      />

      <section className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
        <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
          <div>
            <p className="eyebrow">Aprendizaje</p>
            <h2 className="mt-2 text-lg font-semibold text-white">Feedback incorporado</h2>
          </div>
          <div className="grid grid-cols-3 gap-2 text-center">
            <div className="rounded-md border border-slate-800 bg-slate-950/50 px-4 py-3">
              <p className="text-lg font-semibold text-white">{feedbackStatsQuery.data?.totalLikes ?? 0}</p>
              <p className="text-xs text-slate-400">likes</p>
            </div>
            <div className="rounded-md border border-slate-800 bg-slate-950/50 px-4 py-3">
              <p className="text-lg font-semibold text-white">{feedbackStatsQuery.data?.totalDislikes ?? 0}</p>
              <p className="text-xs text-slate-400">dislikes</p>
            </div>
            <div className="rounded-md border border-slate-800 bg-slate-950/50 px-4 py-3">
              <p className="text-lg font-semibold text-white">{feedbackStatsQuery.data?.hiddenCount ?? 0}</p>
              <p className="text-xs text-slate-400">ocultos</p>
            </div>
          </div>
        </div>
        {feedbackStatsQuery.data?.mostLikedGenres.length ? (
          <div className="mt-4 flex flex-wrap gap-2">
            {feedbackStatsQuery.data.mostLikedGenres.map((item) => (
              <span key={item.genre} className="rounded-md bg-cyan-300/10 px-2 py-1 text-xs font-medium text-cyan-100">
                {item.genre} - {item.count}
              </span>
            ))}
          </div>
        ) : (
          <p className="mt-4 text-sm text-slate-400">Aún no hay géneros favoritos detectados.</p>
        )}
      </section>

      {recommendationMutation.isPending ? (
        <section className="rounded-lg border border-cyan-300/20 bg-cyan-300/10 p-6">
          <div className="flex items-center gap-3 text-cyan-100">
            <Sparkles className="h-5 w-5 animate-pulse" />
            <div className="h-2 w-44 overflow-hidden rounded-full bg-slate-800">
              <div className="h-full w-1/2 animate-pulse rounded-full bg-cyan-300" />
            </div>
            <span className="text-sm font-medium">Consultando tu biblioteca</span>
          </div>
        </section>
      ) : null}

      {recommendationMutation.isError ? (
        <section className="rounded-lg border border-red-400/20 bg-red-400/10 p-5 text-sm text-red-100">
          La IA local no está disponible. Revisa Ollama.
        </section>
      ) : null}

      {recommendationMutation.data ? (
        <section className="space-y-5">
          <div className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
            <p className="text-sm leading-6 text-slate-200">{recommendationMutation.data.message}</p>
          </div>

          {recommendations.length === 0 ? (
            <EmptyState title="Sin recomendaciones" description="Prueba a relajar los filtros o pedir algo más amplio." />
          ) : null}

          {recommendations.length > 0 && visibleRecommendations.length === 0 ? (
            <EmptyState title="Todas ocultas" description="Vuelve a preguntar para recibir otras opciones." />
          ) : null}

          <div className="grid gap-5">
            {recommendations.map((recommendation) => (
              <AiRecommendationCard
                key={mediaKey(recommendation)}
                recommendation={recommendation}
                movie={recommendation.movieId ? moviesById.get(recommendation.movieId) : undefined}
                show={showsById.get(recommendation.showId ?? recommendation.mediaId)}
                selected={selectedMediaKey === mediaKey(recommendation)}
                hidden={hiddenMediaKeys.includes(mediaKey(recommendation))}
                pendingAction={pendingFeedback?.mediaId === recommendation.mediaId ? pendingFeedback.action : undefined}
                sentAction={sentFeedback[mediaKey(recommendation)]}
                onFeedback={(action) => handleFeedback(recommendation.mediaId, recommendation.mediaType, action)}
              />
            ))}
          </div>
        </section>
      ) : null}

    </div>
  );
}

function mediaKey(recommendation: { mediaType: "movie" | "show"; mediaId: number; movieId?: number }) {
  return `${recommendation.mediaType}:${recommendation.mediaId || recommendation.movieId}`;
}
