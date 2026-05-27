import { Search } from "lucide-react";
import { useMemo, useState } from "react";
import { EmptyState, ErrorState, LoadingState } from "../components/StateMessage";
import { ShowCard } from "../components/shows/ShowCard";
import { useShows } from "../hooks";
import { useI18n } from "../i18n";
import type { Show } from "../types";

type StatusFilter = "all" | Show["status"];
type SortKey = "rating" | "year" | "addedAt" | "episodes";

export function ShowsPage() {
  const { t } = useI18n();
  const showsQuery = useShows();
  const [search, setSearch] = useState("");
  const [genre, setGenre] = useState("all");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [maxEpisodeDuration, setMaxEpisodeDuration] = useState("all");
  const [sortBy, setSortBy] = useState<SortKey>("rating");

  const shows = showsQuery.data ?? [];
  const genres = useMemo(
    () => Array.from(new Set(shows.flatMap((show) => show.genres))).filter(Boolean).sort(),
    [shows]
  );

  const filteredShows = useMemo(() => {
    const normalizedSearch = search.trim().toLowerCase();

    return shows
      .filter((show) => {
        const matchesSearch =
          normalizedSearch.length === 0 ||
          show.title.toLowerCase().includes(normalizedSearch) ||
          String(show.year).includes(normalizedSearch);
        const matchesGenre = genre === "all" || show.genres.includes(genre);
        const matchesStatus = status === "all" || show.status === status;
        const durationLimit = maxEpisodeDuration === "all" ? 0 : Number(maxEpisodeDuration) * 60000;
        const matchesDuration = durationLimit === 0 || (show.averageEpisodeDuration > 0 && show.averageEpisodeDuration <= durationLimit);

        return matchesSearch && matchesGenre && matchesStatus && matchesDuration;
      })
      .sort((a, b) => compareShows(a, b, sortBy));
  }, [genre, maxEpisodeDuration, search, shows, sortBy, status]);

  return (
    <div className="space-y-8">
      <section className="page-heading">
        <p className="eyebrow">{t("movies.eyebrow")}</p>
        <h1>{t("shows.title")}</h1>
      </section>

      <section className="rounded-lg border border-slate-800 bg-slate-900/80 p-4">
        <div className="grid gap-3 md:grid-cols-[1fr_170px_170px_170px_170px]">
          <label className="relative block">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-500" />
            <input
              className="form-control pl-10"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder={t("movies.searchPlaceholder")}
              type="search"
            />
          </label>
          <select className="form-control" value={genre} onChange={(event) => setGenre(event.target.value)}>
            <option value="all">{t("movies.allGenres")}</option>
            {genres.map((item) => (
              <option key={item} value={item}>
                {item}
              </option>
            ))}
          </select>
          <select className="form-control" value={status} onChange={(event) => setStatus(event.target.value as StatusFilter)}>
            <option value="all">{t("shows.all")}</option>
            <option value="not_started">{t("shows.notStarted")}</option>
            <option value="in_progress">{t("shows.inProgress")}</option>
            <option value="completed">{t("shows.completed")}</option>
            <option value="abandoned">{t("shows.abandoned")}</option>
          </select>
          <select className="form-control" value={maxEpisodeDuration} onChange={(event) => setMaxEpisodeDuration(event.target.value)}>
            <option value="all">{t("shows.anyDuration")}</option>
            <option value="25">{t("shows.upToMinutes", { count: 25 })}</option>
            <option value="45">{t("shows.upToMinutes", { count: 45 })}</option>
            <option value="60">{t("shows.upToMinutes", { count: 60 })}</option>
          </select>
          <select className="form-control" value={sortBy} onChange={(event) => setSortBy(event.target.value as SortKey)}>
            <option value="rating">{t("movies.rating")}</option>
            <option value="episodes">{t("shows.pendingEpisodes")}</option>
            <option value="year">{t("movies.year")}</option>
            <option value="addedAt">{t("movies.addedAt")}</option>
          </select>
        </div>
      </section>

      {showsQuery.isLoading ? <LoadingState title={t("shows.loading")} /> : null}
      {showsQuery.isError ? <ErrorState title={t("movies.loadErrorTitle")} description={t("shows.loadErrorDescription")} /> : null}
      {!showsQuery.isLoading && shows.length === 0 ? (
        <EmptyState title={t("shows.emptyTitle")} description={t("shows.emptyDescription")} />
      ) : null}
      {!showsQuery.isLoading && shows.length > 0 && filteredShows.length === 0 ? (
        <EmptyState title={t("movies.noResultsTitle")} description={t("movies.noResultsDescription")} />
      ) : null}

      <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4 2xl:grid-cols-5">
        {filteredShows.map((show) => (
          <ShowCard key={show.id} show={show} />
        ))}
      </section>
    </div>
  );
}

function compareShows(a: Show, b: Show, sortBy: SortKey) {
  if (sortBy === "rating") {
    return b.rating - a.rating;
  }
  if (sortBy === "episodes") {
    return a.unwatchedEpisodes - b.unwatchedEpisodes;
  }
  if (sortBy === "year") {
    return b.year - a.year;
  }

  return new Date(b.addedAt).getTime() - new Date(a.addedAt).getTime();
}
