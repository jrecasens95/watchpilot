import { Film, ListVideo, Settings, Sparkles, Star, Tv } from "lucide-react";
import { Link } from "react-router-dom";
import { EmptyState, ErrorState, LoadingState } from "../components/StateMessage";
import { StatCard } from "../components/StatCard";
import { MoviePoster } from "../components/MoviePoster";
import { useMovies, useRecommendations, useShows } from "../hooks";
import { useI18n } from "../i18n";
import { formatDuration } from "../services/formatters";

export function DashboardPage() {
  const { t } = useI18n();
  const moviesQuery = useMovies();
  const showsQuery = useShows();
  const recommendationsQuery = useRecommendations();

  if (moviesQuery.isLoading || showsQuery.isLoading) {
    return <LoadingState title={t("dashboard.loadingLibrary")} />;
  }

  if (moviesQuery.isError || showsQuery.isError) {
    return (
      <ErrorState
        title={t("dashboard.backendErrorTitle")}
        description={t("dashboard.backendErrorDescription")}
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
          <p className="eyebrow">{t("dashboard.eyebrow")}</p>
          <h1>{t("nav.dashboard")}</h1>
        </div>
        <Link className="secondary-button w-fit" to="/settings">
          <Settings className="h-4 w-4" />
          {t("nav.settings")}
        </Link>
      </section>

      {!hasLibraryData ? (
        <section className="rounded-lg border border-cyan-300/20 bg-cyan-300/10 p-5">
          <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div>
              <p className="text-sm font-semibold text-cyan-100">{t("dashboard.firstSyncTitle")}</p>
              <p className="mt-1 max-w-2xl text-sm leading-6 text-slate-300">
                {t("dashboard.firstSyncDescription")}
              </p>
            </div>
            <Link className="primary-button w-fit" to="/settings">
              <Sparkles className="h-4 w-4" />
              {t("dashboard.start")}
            </Link>
          </div>
        </section>
      ) : null}

      <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <StatCard icon={Film} label={t("dashboard.movies")} value={movies.length} detail={t("dashboard.pending", { count: pendingMovies })} />
        <StatCard icon={Tv} label={t("dashboard.shows")} value={shows.length} detail={t("dashboard.activeShowsDetail", { count: activeShows })} />
        <StatCard icon={ListVideo} label={t("dashboard.pendingEpisodes")} value={pendingEpisodes} detail={t("dashboard.syncedShows")} />
        <StatCard
          icon={Star}
          label={t("dashboard.averageRating")}
          value={movies.length ? (movies.reduce((sum, movie) => sum + movie.rating, 0) / movies.length).toFixed(1) : t("common.na")}
          detail={t("dashboard.libraryAverage")}
        />
      </section>

      <section className="grid gap-5 xl:grid-cols-[1fr_420px]">
        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
        <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
          <div>
            <p className="text-sm text-cyan-200">{t("dashboard.mainRecommendation")}</p>
            <h2 className="mt-1 text-2xl font-semibold text-white">{t("dashboard.whatToWatch")}</h2>
          </div>
          <Link className="secondary-button" to="/recommendations">
            {t("dashboard.viewAll")}
          </Link>
        </div>

        {recommendationsQuery.isLoading ? <LoadingState title={t("dashboard.calculatingRecommendation")} /> : null}
        {recommendationsQuery.isError ? (
          <ErrorState title={t("dashboard.recommendationsError")} description={t("dashboard.apiError")} />
        ) : null}
        {!recommendationsQuery.isLoading && !mainRecommendation ? (
          <EmptyState title={t("dashboard.noRecommendationsYet")} description={t("dashboard.syncMoviesToStart")} />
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
                {mainRecommendation.year || t("common.noYear")} · {formatDuration(mainRecommendation.duration)}
              </p>
              <h3 className="mt-2 text-3xl font-semibold text-white">{mainRecommendation.title}</h3>
              <p className="mt-4 max-w-3xl text-sm leading-6 text-slate-300">
                {mainRecommendation.summary || t("common.noSummary")}
              </p>
            </div>
          </div>
        ) : null}
        </article>

        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
          <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
            <div>
              <p className="text-sm text-cyan-200">{t("dashboard.shows")}</p>
              <h2 className="mt-1 text-2xl font-semibold text-white">{t("dashboard.continueWatching")}</h2>
            </div>
            <Link className="secondary-button" to="/shows">
              {t("dashboard.viewShows")}
            </Link>
          </div>

          {!nextShow ? (
            <EmptyState title={t("dashboard.noPendingShows")} description={t("dashboard.syncShowLibrary")} />
          ) : (
            <div className="grid gap-4 sm:grid-cols-[120px_1fr] xl:grid-cols-1">
              <MoviePoster src={nextShow.posterUrl} title={nextShow.title} className="aspect-[2/3] w-full rounded-lg" />
              <div>
                <p className="text-sm text-slate-400">
                  {nextShow.year || t("common.noYear")} · {t("dashboard.seasons", { count: nextShow.seasonCount || 0 })}
                </p>
                <h3 className="mt-2 text-2xl font-semibold text-white">{nextShow.title}</h3>
                <p className="mt-3 text-sm text-cyan-200">{t("dashboard.pendingEpisodesCount", { count: nextShow.unwatchedEpisodes })}</p>
                <p className="mt-3 line-clamp-4 text-sm leading-6 text-slate-300">
                  {nextShow.summary || t("common.noSummary")}
                </p>
              </div>
            </div>
          )}
        </article>
      </section>
    </div>
  );
}
