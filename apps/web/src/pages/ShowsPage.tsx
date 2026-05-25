import { Search } from "lucide-react";
import { useMemo, useState } from "react";
import { EmptyState, ErrorState, LoadingState } from "../components/StateMessage";
import { ShowCard } from "../components/ShowCard";
import { useShows } from "../hooks";
import type { Show } from "../types";

type WatchedFilter = "all" | "watched" | "unwatched";
type SortKey = "rating" | "year" | "addedAt" | "episodes";

export function ShowsPage() {
  const showsQuery = useShows();
  const [search, setSearch] = useState("");
  const [genre, setGenre] = useState("all");
  const [watched, setWatched] = useState<WatchedFilter>("all");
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
        const matchesWatched =
          watched === "all" || (watched === "watched" && show.watched) || (watched === "unwatched" && !show.watched);

        return matchesSearch && matchesGenre && matchesWatched;
      })
      .sort((a, b) => compareShows(a, b, sortBy));
  }, [genre, search, shows, sortBy, watched]);

  return (
    <div className="space-y-8">
      <section className="page-heading">
        <p className="eyebrow">Biblioteca</p>
        <h1>Series</h1>
      </section>

      <section className="rounded-lg border border-slate-800 bg-slate-900/80 p-4">
        <div className="grid gap-3 md:grid-cols-[1fr_180px_180px_180px]">
          <label className="relative block">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-500" />
            <input
              className="form-control pl-10"
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Buscar por título o año"
              type="search"
            />
          </label>
          <select className="form-control" value={genre} onChange={(event) => setGenre(event.target.value)}>
            <option value="all">Todos los géneros</option>
            {genres.map((item) => (
              <option key={item} value={item}>
                {item}
              </option>
            ))}
          </select>
          <select className="form-control" value={watched} onChange={(event) => setWatched(event.target.value as WatchedFilter)}>
            <option value="all">Todas</option>
            <option value="unwatched">Con pendientes</option>
            <option value="watched">Completadas</option>
          </select>
          <select className="form-control" value={sortBy} onChange={(event) => setSortBy(event.target.value as SortKey)}>
            <option value="rating">Rating</option>
            <option value="episodes">Episodios pendientes</option>
            <option value="year">Año</option>
            <option value="addedAt">Fecha añadida</option>
          </select>
        </div>
      </section>

      {showsQuery.isLoading ? <LoadingState title="Cargando series" /> : null}
      {showsQuery.isError ? <ErrorState title="No se pudo cargar la biblioteca" description="El backend no respondió a GET /shows." /> : null}
      {!showsQuery.isLoading && shows.length === 0 ? (
        <EmptyState title="No hay series" description="Sincroniza una biblioteca Plex de tipo show desde Ajustes." />
      ) : null}
      {!showsQuery.isLoading && shows.length > 0 && filteredShows.length === 0 ? (
        <EmptyState title="Sin resultados" description="Prueba con otro buscador o filtro." />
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
    return b.unwatchedEpisodeCount - a.unwatchedEpisodeCount;
  }
  if (sortBy === "year") {
    return b.year - a.year;
  }

  return new Date(b.addedAt).getTime() - new Date(a.addedAt).getTime();
}
