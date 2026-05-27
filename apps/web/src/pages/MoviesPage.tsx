import { Search } from "lucide-react";
import { useMemo, useState } from "react";
import { EmptyState, ErrorState, LoadingState } from "../components/StateMessage";
import { MovieCard } from "../components/MovieCard";
import { useMovies } from "../hooks";
import { useI18n } from "../i18n";
import type { Movie } from "../types";

type WatchedFilter = "all" | "watched" | "unwatched";
type SortKey = "rating" | "duration" | "year" | "addedAt";

export function MoviesPage() {
  const { t } = useI18n();
  const moviesQuery = useMovies();
  const [search, setSearch] = useState("");
  const [genre, setGenre] = useState("all");
  const [watched, setWatched] = useState<WatchedFilter>("all");
  const [sortBy, setSortBy] = useState<SortKey>("rating");

  const movies = moviesQuery.data ?? [];
  const genres = useMemo(
    () => Array.from(new Set(movies.flatMap((movie) => movie.genres))).filter(Boolean).sort(),
    [movies]
  );

  const filteredMovies = useMemo(() => {
    const normalizedSearch = search.trim().toLowerCase();

    return movies
      .filter((movie) => {
        const matchesSearch =
          normalizedSearch.length === 0 ||
          movie.title.toLowerCase().includes(normalizedSearch) ||
          String(movie.year).includes(normalizedSearch);
        const matchesGenre = genre === "all" || movie.genres.includes(genre);
        const matchesWatched =
          watched === "all" || (watched === "watched" && movie.watched) || (watched === "unwatched" && !movie.watched);

        return matchesSearch && matchesGenre && matchesWatched;
      })
      .sort((a, b) => compareMovies(a, b, sortBy));
  }, [genre, movies, search, sortBy, watched]);

  return (
    <div className="space-y-8">
      <section className="page-heading">
        <p className="eyebrow">{t("movies.eyebrow")}</p>
        <h1>{t("movies.title")}</h1>
      </section>

      <section className="rounded-lg border border-slate-800 bg-slate-900/80 p-4">
        <div className="grid gap-3 md:grid-cols-[1fr_180px_180px_180px]">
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
          <select className="form-control" value={watched} onChange={(event) => setWatched(event.target.value as WatchedFilter)}>
            <option value="all">{t("movies.all")}</option>
            <option value="unwatched">{t("movies.unwatched")}</option>
            <option value="watched">{t("movies.watched")}</option>
          </select>
          <select className="form-control" value={sortBy} onChange={(event) => setSortBy(event.target.value as SortKey)}>
            <option value="rating">{t("movies.rating")}</option>
            <option value="duration">{t("movies.duration")}</option>
            <option value="year">{t("movies.year")}</option>
            <option value="addedAt">{t("movies.addedAt")}</option>
          </select>
        </div>
      </section>

      {moviesQuery.isLoading ? <LoadingState title={t("movies.loading")} /> : null}
      {moviesQuery.isError ? (
        <ErrorState title={t("movies.loadErrorTitle")} description={t("movies.loadErrorDescription")} />
      ) : null}
      {!moviesQuery.isLoading && movies.length === 0 ? (
        <EmptyState title={t("movies.emptyTitle")} description={t("movies.emptyDescription")} />
      ) : null}
      {!moviesQuery.isLoading && movies.length > 0 && filteredMovies.length === 0 ? (
        <EmptyState title={t("movies.noResultsTitle")} description={t("movies.noResultsDescription")} />
      ) : null}

      <section className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4 2xl:grid-cols-5">
        {filteredMovies.map((movie) => (
          <MovieCard key={movie.id} movie={movie} />
        ))}
      </section>
    </div>
  );
}

function compareMovies(a: Movie, b: Movie, sortBy: SortKey) {
  if (sortBy === "rating") {
    return b.rating - a.rating;
  }
  if (sortBy === "duration") {
    return a.duration - b.duration;
  }
  if (sortBy === "year") {
    return b.year - a.year;
  }

  return new Date(b.addedAt).getTime() - new Date(a.addedAt).getTime();
}
