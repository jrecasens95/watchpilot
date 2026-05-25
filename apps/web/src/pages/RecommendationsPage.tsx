import { useState } from "react";
import { EmptyState, ErrorState, LoadingState } from "../components/StateMessage";
import { RecommendationCard } from "../components/RecommendationCard";
import { useRecommendations } from "../hooks";

export function RecommendationsPage() {
  const [selectedMovieId, setSelectedMovieId] = useState<number | null>(null);
  const recommendationsQuery = useRecommendations();

  return (
    <div className="space-y-8">
      <section className="page-heading">
        <p className="eyebrow">WatchPilot</p>
        <h1>Recomendaciones</h1>
      </section>

      {recommendationsQuery.isLoading ? <LoadingState title="Buscando 3 opciones para hoy" /> : null}
      {recommendationsQuery.isError ? (
        <ErrorState
          title="No se pudieron cargar recomendaciones"
          description="Comprueba que el backend esté respondiendo y que haya películas sincronizadas."
        />
      ) : null}
      {!recommendationsQuery.isLoading && !recommendationsQuery.data?.length ? (
        <EmptyState title="No hay recomendaciones" description="Sincroniza películas o revisa que existan películas no vistas." />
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
