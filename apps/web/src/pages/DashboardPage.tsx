import { Film, ListVideo, Settings, Sparkles, Star, Tv } from "lucide-react";
import { Link } from "react-router-dom";
import { EmptyState, ErrorState, LoadingState } from "../components/StateMessage";
import { StatCard } from "../components/StatCard";
import { MoviePoster } from "../components/MoviePoster";
import { useMovies, useRecommendations, useShows } from "../hooks";
import { formatDuration } from "../services/formatters";

export function DashboardPage() {
  const moviesQuery = useMovies();
  const showsQuery = useShows();
  const recommendationsQuery = useRecommendations();

  if (moviesQuery.isLoading || showsQuery.isLoading) {
    return <LoadingState title="Cargando biblioteca" />;
  }

  if (moviesQuery.isError || showsQuery.isError) {
    return (
      <ErrorState
        title="No se pudo conectar con el backend"
        description="Revisa que la API esté levantada. En Docker, el frontend debe usar el mismo origen de la app."
      />
    );
  }

  const movies = moviesQuery.data ?? [];
  const shows = showsQuery.data ?? [];
  const watchedMovies = movies.filter((movie) => movie.watched).length;
  const pendingMovies = movies.length - watchedMovies;
  const pendingEpisodes = shows.reduce((sum, show) => sum + show.unwatchedEpisodes, 0);
  const activeShows = shows.filter((show) => show.status === "in_progress" && show.unwatchedEpisodes > 0).length;
  const mainRecommendation = recommendationsQuery.data?.[0];
  const nextShow = [...shows]
    .filter((show) => show.unwatchedEpisodes > 0)
    .sort((a, b) => b.rating - a.rating || a.unwatchedEpisodes - b.unwatchedEpisodes)[0];
  const hasLibraryData = movies.length > 0 || shows.length > 0;

  return (
    <div className="space-y-8">
      <section className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div className="page-heading">
          <p className="eyebrow">Panel local</p>
          <h1>Dashboard</h1>
        </div>
        <Link className="secondary-button w-fit" to="/settings">
          <Settings className="h-4 w-4" />
          Ajustes
        </Link>
      </section>

      {!hasLibraryData ? (
        <section className="rounded-lg border border-cyan-300/20 bg-cyan-300/10 p-5">
          <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div>
              <p className="text-sm font-semibold text-cyan-100">Primera sincronización pendiente</p>
              <p className="mt-1 max-w-2xl text-sm leading-6 text-slate-300">
                Conecta Plex desde Ajustes y sincroniza una biblioteca para activar el panel, recomendaciones y progreso.
              </p>
            </div>
            <Link className="primary-button w-fit" to="/settings">
              <Sparkles className="h-4 w-4" />
              Empezar
            </Link>
          </div>
        </section>
      ) : null}

      <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <StatCard icon={Film} label="Películas" value={movies.length} detail={`${pendingMovies} pendientes`} />
        <StatCard icon={Tv} label="Series" value={shows.length} detail={`${activeShows} con episodios pendientes`} />
        <StatCard icon={ListVideo} label="Episodios pendientes" value={pendingEpisodes} detail="En series sincronizadas" />
        <StatCard
          icon={Star}
          label="Rating medio"
          value={movies.length ? (movies.reduce((sum, movie) => sum + movie.rating, 0) / movies.length).toFixed(1) : "N/A"}
          detail="Media de la biblioteca"
        />
      </section>

      <section className="grid gap-5 xl:grid-cols-[1fr_420px]">
        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
        <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
          <div>
            <p className="text-sm text-cyan-200">Recomendación principal del día</p>
            <h2 className="mt-1 text-2xl font-semibold text-white">Qué ver hoy</h2>
          </div>
          <Link className="secondary-button" to="/recommendations">
            Ver todas
          </Link>
        </div>

        {recommendationsQuery.isLoading ? <LoadingState title="Calculando recomendación" /> : null}
        {recommendationsQuery.isError ? (
          <ErrorState title="No se pudieron cargar recomendaciones" description="La API respondió con un error." />
        ) : null}
        {!recommendationsQuery.isLoading && !mainRecommendation ? (
          <EmptyState title="Sin recomendaciones todavía" description="Sincroniza una biblioteca de películas para empezar." />
        ) : null}
        {mainRecommendation ? (
          <div className="grid gap-5 md:grid-cols-[180px_1fr]">
            <MoviePoster
              src={mainRecommendation.posterUrl}
              title={mainRecommendation.title}
              className="aspect-[2/3] w-full rounded-lg"
            />
            <div className="flex flex-col justify-center">
              <p className="text-sm text-slate-400">
                {mainRecommendation.year || "Sin año"} · {formatDuration(mainRecommendation.duration)}
              </p>
              <h3 className="mt-2 text-3xl font-semibold text-white">{mainRecommendation.title}</h3>
              <p className="mt-4 max-w-3xl text-sm leading-6 text-slate-300">
                {mainRecommendation.summary || "Sin resumen disponible."}
              </p>
            </div>
          </div>
        ) : null}
        </article>

        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
          <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
            <div>
              <p className="text-sm text-cyan-200">Series</p>
              <h2 className="mt-1 text-2xl font-semibold text-white">Continuar viendo</h2>
            </div>
            <Link className="secondary-button" to="/shows">
              Ver series
            </Link>
          </div>

          {!nextShow ? (
            <EmptyState title="Sin series pendientes" description="Sincroniza una biblioteca de tipo show desde Ajustes." />
          ) : (
            <div className="grid gap-4 sm:grid-cols-[120px_1fr] xl:grid-cols-1">
              <MoviePoster src={nextShow.posterUrl} title={nextShow.title} className="aspect-[2/3] w-full rounded-lg" />
              <div>
                <p className="text-sm text-slate-400">
                  {nextShow.year || "Sin año"} · {nextShow.seasonCount || 0} temporadas
                </p>
                <h3 className="mt-2 text-2xl font-semibold text-white">{nextShow.title}</h3>
                <p className="mt-3 text-sm text-cyan-200">{nextShow.unwatchedEpisodes} episodios pendientes</p>
                <p className="mt-3 line-clamp-4 text-sm leading-6 text-slate-300">
                  {nextShow.summary || "Sin resumen disponible."}
                </p>
              </div>
            </div>
          )}
        </article>
      </section>
    </div>
  );
}
