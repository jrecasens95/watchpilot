import { useQuery } from "@tanstack/react-query";
import { CheckCircle2, RefreshCw, Server, XCircle } from "lucide-react";
import { ErrorState, LoadingState } from "../components/StateMessage";
import { usePlexLibraries, useSyncMovies, useSyncShows } from "../hooks";
import { getHealth } from "../services/api";

export function SettingsPage() {
  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: getHealth,
    retry: 1,
    refetchInterval: 30000
  });
  const librariesQuery = usePlexLibraries();
  const syncMoviesMutation = useSyncMovies();
  const syncShowsMutation = useSyncShows();
  const isSyncing = syncMoviesMutation.isPending || syncShowsMutation.isPending;

  return (
    <div className="space-y-8">
      <section className="page-heading">
        <p className="eyebrow">Sistema</p>
        <h1>Ajustes</h1>
      </section>

      <section className="grid gap-4 lg:grid-cols-[360px_1fr]">
        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
          <div className="flex items-center gap-3">
            <div className="rounded-lg bg-cyan-400/10 p-2 text-cyan-200">
              <Server className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-white">Backend</h2>
              <p className="text-sm text-slate-400">Estado de la API local</p>
            </div>
          </div>
          <div className="mt-5 rounded-lg border border-slate-800 bg-slate-950/60 p-4">
            {healthQuery.isLoading ? (
              <p className="text-sm text-slate-300">Comprobando estado...</p>
            ) : healthQuery.isError ? (
              <div className="flex items-center gap-2 text-rose-200">
                <XCircle className="h-5 w-5" />
                <span>No responde</span>
              </div>
            ) : (
              <div className="flex items-center gap-2 text-emerald-200">
                <CheckCircle2 className="h-5 w-5" />
                <span>{healthQuery.data?.status ?? "ok"}</span>
              </div>
            )}
          </div>
        </article>

        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
          <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 className="text-lg font-semibold text-white">Bibliotecas Plex</h2>
              <p className="text-sm text-slate-400">Elige una sección para sincronizar películas o series</p>
            </div>
            <button className="secondary-button" type="button" onClick={() => void librariesQuery.refetch()}>
              <RefreshCw className="h-4 w-4" />
              Actualizar
            </button>
          </div>

          {librariesQuery.isLoading ? <LoadingState title="Cargando bibliotecas Plex" /> : null}
          {librariesQuery.isError ? (
            <ErrorState title="No se pudo conectar con Plex" description="Revisa PLEX_URL y PLEX_TOKEN en el backend." />
          ) : null}

          <div className="grid gap-3">
            {librariesQuery.data?.map((library) => {
              const isMovieLibrary = library.type === "movie";
              const isShowLibrary = library.type === "show";
              const canSync = isMovieLibrary || isShowLibrary;
              const syncLabel = isShowLibrary ? "Sincronizar series" : "Sincronizar películas";

              return (
                <div
                  key={library.id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-800 bg-slate-950/60 p-4"
                >
                  <div>
                    <h3 className="font-semibold text-white">{library.title}</h3>
                    <p className="text-sm text-slate-400">
                      Section {library.id} · {library.type}
                    </p>
                  </div>
                  <button
                    className="primary-button"
                    type="button"
                    disabled={!canSync || isSyncing}
                    onClick={() => {
                      if (isShowLibrary) {
                        syncShowsMutation.mutate(library.id);
                        return;
                      }
                      syncMoviesMutation.mutate(library.id);
                    }}
                  >
                    {isSyncing ? "Sincronizando..." : canSync ? syncLabel : "No compatible"}
                  </button>
                </div>
              );
            })}
          </div>

          {!librariesQuery.isLoading && librariesQuery.data?.length === 0 ? (
            <p className="rounded-lg border border-slate-800 bg-slate-950/60 p-4 text-sm text-slate-400">
              No hay bibliotecas disponibles.
            </p>
          ) : null}

          {syncMoviesMutation.isSuccess ? (
            <p className="mt-4 rounded-lg border border-emerald-400/20 bg-emerald-400/10 p-3 text-sm text-emerald-200">
              Sincronización completada: {syncMoviesMutation.data.synced} películas.
            </p>
          ) : null}
          {syncShowsMutation.isSuccess ? (
            <p className="mt-4 rounded-lg border border-emerald-400/20 bg-emerald-400/10 p-3 text-sm text-emerald-200">
              Sincronización completada: {syncShowsMutation.data.synced} series.
            </p>
          ) : null}
          {syncMoviesMutation.isError || syncShowsMutation.isError ? (
            <p className="mt-4 rounded-lg border border-rose-400/20 bg-rose-400/10 p-3 text-sm text-rose-200">
              No se pudo sincronizar la biblioteca.
            </p>
          ) : null}
        </article>
      </section>
    </div>
  );
}
