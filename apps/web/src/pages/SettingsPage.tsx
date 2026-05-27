import { useQuery } from "@tanstack/react-query";
import {
  Bot,
  CheckCircle2,
  Database,
  RefreshCw,
  Server,
  ShieldAlert,
  XCircle,
} from "lucide-react";
import { ErrorState, LoadingState } from "../components/StateMessage";
import { usePlexLibraries, useSyncMovies, useSyncShows } from "../hooks";
import { getApiBaseUrl, getHealth } from "../services/api";
import { getAiStatus } from "../services/aiService";

export function SettingsPage() {
  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: getHealth,
    retry: 1,
    refetchInterval: 30000,
  });
  const aiStatusQuery = useQuery({
    queryKey: ["ai", "status"],
    queryFn: getAiStatus,
    retry: 1,
    refetchInterval: 30000,
  });
  const librariesQuery = usePlexLibraries();
  const syncMoviesMutation = useSyncMovies();
  const syncShowsMutation = useSyncShows();
  const isSyncing = syncMoviesMutation.isPending || syncShowsMutation.isPending;
  const apiBaseUrl = getApiBaseUrl();

  return (
    <div className="space-y-8">
      <section className="page-heading">
        <p className="eyebrow">Sistema</p>
        <h1>Ajustes</h1>
      </section>

      <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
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
          <div className="flex items-center gap-3">
            <div className="rounded-lg bg-emerald-400/10 p-2 text-emerald-200">
              <Database className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-white">API</h2>
              <p className="text-sm text-slate-400">Origen activo</p>
            </div>
          </div>
          <p className="mt-5 break-all rounded-lg border border-slate-800 bg-slate-950/60 p-4 text-sm text-slate-300">
            {apiBaseUrl}
          </p>
        </article>

        <article
          className={`rounded-lg border p-5 ${
            aiStatusQuery.data?.available
              ? "border-emerald-400/20 bg-emerald-400/10"
              : aiStatusQuery.isLoading
                ? "border-slate-800 bg-slate-900/80"
                : "border-red-400/20 bg-red-400/10"
          }`}
        >
          <div className="flex items-center gap-3">
            <div className="rounded-lg bg-violet-400/10 p-2 text-violet-200">
              <Bot className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-white">IA local</h2>
              <p className="text-sm text-slate-400">Ollama opcional</p>
            </div>
          </div>
          <div className="mt-5 space-y-3 rounded-lg border border-slate-800 bg-slate-950/60 p-4 text-sm">
            {aiStatusQuery.isLoading ? (
              <p className="text-slate-300">Comprobando IA local...</p>
            ) : aiStatusQuery.data?.available ? (
              <div className="flex items-center gap-2 text-emerald-200">
                <CheckCircle2 className="h-5 w-5" />
                <span>Disponible</span>
              </div>
            ) : (
              <div className="flex items-center gap-2 text-rose-200">
                <XCircle className="h-5 w-5" />
                <span>No disponible</span>
              </div>
            )}
            <dl className="space-y-2 text-slate-300">
              <div>
                <dt className="text-xs uppercase text-slate-500">URL</dt>
                <dd className="break-all">
                  {aiStatusQuery.data?.url ?? "Sin respuesta"}
                </dd>
              </div>
              <div>
                <dt className="text-xs uppercase text-slate-500">Modelo</dt>
                <dd>{aiStatusQuery.data?.model ?? "Sin configurar"}</dd>
              </div>
              {aiStatusQuery.data?.error ? (
                <div>
                  <dt className="text-xs uppercase text-slate-500">Error</dt>
                  <dd className="break-words text-rose-100">
                    {aiStatusQuery.data.error}
                  </dd>
                </div>
              ) : null}
            </dl>
            <button
              className="secondary-button w-full"
              type="button"
              onClick={() => void aiStatusQuery.refetch()}
            >
              <RefreshCw className="h-4 w-4" />
              Verificar IA
            </button>
          </div>
        </article>
      </section>

      <section className="grid gap-4">
        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
          <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 className="text-lg font-semibold text-white">
                Bibliotecas Plex
              </h2>
              <p className="text-sm text-slate-400">
                Elige una sección para sincronizar películas o series
              </p>
            </div>
            <button
              className="secondary-button"
              type="button"
              onClick={() => void librariesQuery.refetch()}
            >
              <RefreshCw className="h-4 w-4" />
              Actualizar
            </button>
          </div>

          {librariesQuery.isLoading ? (
            <LoadingState title="Cargando bibliotecas Plex" />
          ) : null}
          {librariesQuery.isError ? (
            <ErrorState
              title="No se pudo conectar con Plex"
              description="Revisa PLEX_URL y PLEX_TOKEN en el backend."
            />
          ) : null}

          <div className="grid gap-3">
            {librariesQuery.data?.map((library) => {
              const isMovieLibrary = library.type === "movie";
              const isShowLibrary = library.type === "show";
              const canSync = isMovieLibrary || isShowLibrary;
              const syncLabel = isShowLibrary
                ? "Sincronizar series"
                : "Sincronizar películas";

              return (
                <div
                  key={library.id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-800 bg-slate-950/60 p-4"
                >
                  <div>
                    <h3 className="font-semibold text-white">
                      {library.title}
                    </h3>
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
                    {isSyncing
                      ? "Sincronizando..."
                      : canSync
                        ? syncLabel
                        : "No compatible"}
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
              Sincronización completada: {syncMoviesMutation.data.synced}{" "}
              películas.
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
