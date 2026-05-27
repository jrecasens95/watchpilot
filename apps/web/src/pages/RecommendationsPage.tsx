import { useState } from "react";
import { EmptyState, ErrorState, LoadingState } from "../components/StateMessage";
import { RecommendationCard } from "../components/RecommendationCard";
import { useRecommendations } from "../hooks";
import { useI18n } from "../i18n";

export function RecommendationsPage() {
  const { t } = useI18n();
  const [selectedMovieId, setSelectedMovieId] = useState<number | null>(null);
  const recommendationsQuery = useRecommendations();

  return (
    <div className="space-y-8">
      <section className="page-heading">
        <p className="eyebrow">WatchPilot</p>
        <h1>{t("nav.recommendations")}</h1>
      </section>

      {recommendationsQuery.isLoading ? <LoadingState title={t("recommendations.loading")} /> : null}
      {recommendationsQuery.isError ? (
        <ErrorState
          title={t("dashboard.recommendationsError")}
          description={t("recommendations.loadErrorDescription")}
        />
      ) : null}
      {!recommendationsQuery.isLoading && !recommendationsQuery.data?.length ? (
        <EmptyState title={t("recommendations.emptyTitle")} description={t("recommendations.emptyDescription")} />
      ) : null}

      <section className="grid gap-5">
        {recommendationsQuery.data?.map((movie) => (
          <RecommendationCard
            key={movie.id}
            movie={movie}
            selected={selectedMovieId === movie.id}
            onPick={() => setSelectedMovieId(movie.id)}
            onRefresh={() => void recommendationsQuery.refetch()}
          />
        ))}
      </section>
    </div>
  );
}
