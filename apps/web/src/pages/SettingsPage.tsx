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
import { useI18n } from "../i18n";
import { getApiBaseUrl, getHealth } from "../services/api";
import { getAiStatus } from "../services/aiService";

export function SettingsPage() {
  const { t } = useI18n();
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
        <p className="eyebrow">{t("settings.eyebrow")}</p>
        <h1>{t("settings.title")}</h1>
      </section>

      <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
          <div className="flex items-center gap-3">
            <div className="rounded-lg bg-cyan-400/10 p-2 text-cyan-200">
              <Server className="h-5 w-5" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-white">{t("settings.backendTitle")}</h2>
              <p className="text-sm text-slate-400">{t("settings.backendDescription")}</p>
            </div>
          </div>
          <div className="mt-5 rounded-lg border border-slate-800 bg-slate-950/60 p-4">
            {healthQuery.isLoading ? (
              <p className="text-sm text-slate-300">{t("settings.checkingStatus")}</p>
            ) : healthQuery.isError ? (
              <div className="flex items-center gap-2 text-rose-200">
                <XCircle className="h-5 w-5" />
                <span>{t("settings.noResponse")}</span>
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
              <p className="text-sm text-slate-400">{t("settings.apiOrigin")}</p>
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
              <h2 className="text-lg font-semibold text-white">{t("settings.localAiTitle")}</h2>
              <p className="text-sm text-slate-400">{t("settings.ollamaOptional")}</p>
            </div>
          </div>
          <div className="mt-5 space-y-3 rounded-lg border border-slate-800 bg-slate-950/60 p-4 text-sm">
            {aiStatusQuery.isLoading ? (
              <p className="text-slate-300">{t("settings.checkingLocalAi")}</p>
            ) : aiStatusQuery.data?.available ? (
              <div className="flex items-center gap-2 text-emerald-200">
                <CheckCircle2 className="h-5 w-5" />
                <span>{t("settings.available")}</span>
              </div>
            ) : (
              <div className="flex items-center gap-2 text-rose-200">
                <XCircle className="h-5 w-5" />
                <span>{t("settings.unavailable")}</span>
              </div>
            )}
            <dl className="space-y-2 text-slate-300">
              <div>
                <dt className="text-xs uppercase text-slate-500">{t("settings.url")}</dt>
                <dd className="break-all">
                  {aiStatusQuery.data?.url ?? t("settings.noAiResponse")}
                </dd>
              </div>
              <div>
                <dt className="text-xs uppercase text-slate-500">{t("settings.model")}</dt>
                <dd>{aiStatusQuery.data?.model ?? t("settings.notConfigured")}</dd>
              </div>
              {aiStatusQuery.data?.error ? (
                <div>
                  <dt className="text-xs uppercase text-slate-500">{t("common.error")}</dt>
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
              {t("settings.verifyAi")}
            </button>
          </div>
        </article>
      </section>

      <section className="grid gap-4">
        <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
          <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 className="text-lg font-semibold text-white">
                {t("settings.plexLibraries")}
              </h2>
              <p className="text-sm text-slate-400">
                {t("settings.plexLibrariesDescription")}
              </p>
            </div>
            <button
              className="secondary-button"
              type="button"
              onClick={() => void librariesQuery.refetch()}
            >
              <RefreshCw className="h-4 w-4" />
              {t("settings.refresh")}
            </button>
          </div>

          {librariesQuery.isLoading ? (
            <LoadingState title={t("settings.loadingPlexLibraries")} />
          ) : null}
          {librariesQuery.isError ? (
            <ErrorState
              title={t("settings.plexErrorTitle")}
              description={t("settings.plexErrorDescription")}
            />
          ) : null}

          <div className="grid gap-3">
            {librariesQuery.data?.map((library) => {
              const isMovieLibrary = library.type === "movie";
              const isShowLibrary = library.type === "show";
              const canSync = isMovieLibrary || isShowLibrary;
              const syncLabel = isShowLibrary
                ? t("settings.syncShows")
                : t("settings.syncMovies");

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
                      {t("common.section")} {library.id} · {library.type}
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
                      ? t("settings.syncing")
                      : canSync
                        ? syncLabel
                        : t("settings.unsupported")}
                  </button>
                </div>
              );
            })}
          </div>

          {!librariesQuery.isLoading && librariesQuery.data?.length === 0 ? (
            <p className="rounded-lg border border-slate-800 bg-slate-950/60 p-4 text-sm text-slate-400">
              {t("settings.noLibraries")}
            </p>
          ) : null}

          {syncMoviesMutation.isSuccess ? (
            <p className="mt-4 rounded-lg border border-emerald-400/20 bg-emerald-400/10 p-3 text-sm text-emerald-200">
              {t("settings.moviesSyncComplete", { count: syncMoviesMutation.data.synced })}
            </p>
          ) : null}
          {syncShowsMutation.isSuccess ? (
            <p className="mt-4 rounded-lg border border-emerald-400/20 bg-emerald-400/10 p-3 text-sm text-emerald-200">
              {t("settings.showsSyncComplete", { count: syncShowsMutation.data.synced })}
            </p>
          ) : null}
          {syncMoviesMutation.isError || syncShowsMutation.isError ? (
            <p className="mt-4 rounded-lg border border-rose-400/20 bg-rose-400/10 p-3 text-sm text-rose-200">
              {t("settings.syncError")}
            </p>
          ) : null}
        </article>
      </section>
    </div>
  );
}
