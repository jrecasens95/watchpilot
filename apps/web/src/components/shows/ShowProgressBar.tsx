import { useI18n } from "../../i18n";

type ShowProgressBarProps = {
  watched: number;
  total: number;
};

export function ShowProgressBar({ watched, total }: ShowProgressBarProps) {
  const { t } = useI18n();
  const percentage = total > 0 ? Math.round((watched / total) * 100) : 0;

  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-between text-xs text-slate-400">
        <span>{t("shows.progress")}</span>
        <span>{percentage}%</span>
      </div>
      <div className="h-2 overflow-hidden rounded-full bg-slate-800">
        <div className="h-full rounded-full bg-cyan-300" style={{ width: `${Math.min(100, Math.max(0, percentage))}%` }} />
      </div>
      <p className="text-xs text-slate-500">
        {t("shows.episodesProgress", { watched, total: total || 0 })}
      </p>
    </div>
  );
}
