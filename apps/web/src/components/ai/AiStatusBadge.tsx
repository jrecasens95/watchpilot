import { AlertTriangle, Cpu, Loader2 } from "lucide-react";
import { useI18n } from "../../i18n";
import type { AiStatus } from "../../services/aiService";

type AiStatusBadgeProps = {
  status?: AiStatus;
  isLoading?: boolean;
  isError?: boolean;
};

export function AiStatusBadge({ status, isLoading = false, isError = false }: AiStatusBadgeProps) {
  const { t } = useI18n();

  if (isLoading) {
    return (
      <div className="inline-flex items-center gap-2 rounded-lg border border-slate-800 bg-slate-900/80 px-3 py-2 text-sm text-slate-300">
        <Loader2 className="h-4 w-4 animate-spin text-cyan-200" />
        {t("ai.statusChecking")}
      </div>
    );
  }

  const available = Boolean(status?.available) && !isError;

  return (
    <div
      className={`inline-flex max-w-full items-center gap-2 rounded-lg border px-3 py-2 text-sm ${
        available ? "border-emerald-400/20 bg-emerald-400/10 text-emerald-100" : "border-red-400/20 bg-red-400/10 text-red-100"
      }`}
    >
      {available ? <Cpu className="h-4 w-4 shrink-0" /> : <AlertTriangle className="h-4 w-4 shrink-0" />}
      <span className="truncate">
        {available ? t("ai.statusActive") : t("ai.statusUnavailable")}
        {status?.model ? ` · ${status.model}` : ""}
        {!available && status?.error ? ` · ${status.error}` : ""}
      </span>
    </div>
  );
}
