import type { ReactNode } from "react";
import { AlertCircle, Film, Loader2 } from "lucide-react";
import { useI18n } from "../i18n";

type StateMessageProps = {
  title: string;
  description?: string;
  children?: ReactNode;
};

export function LoadingState({ title }: Partial<StateMessageProps>) {
  const { t } = useI18n();

  return (
    <div className="state-card">
      <Loader2 className="h-6 w-6 animate-spin text-cyan-300" />
      <p>{title ?? t("common.loading")}</p>
    </div>
  );
}

export function ErrorState({ title, description, children }: StateMessageProps) {
  return (
    <div className="state-card border-rose-500/30 bg-rose-500/10">
      <AlertCircle className="h-6 w-6 text-rose-300" />
      <div>
        <p className="font-semibold text-rose-100">{title}</p>
        {description ? <p className="mt-1 text-sm text-rose-200/80">{description}</p> : null}
        {children}
      </div>
    </div>
  );
}

export function EmptyState({ title, description, children }: StateMessageProps) {
  return (
    <div className="state-card">
      <Film className="h-6 w-6 text-slate-400" />
      <div>
        <p className="font-semibold text-slate-100">{title}</p>
        {description ? <p className="mt-1 text-sm text-slate-400">{description}</p> : null}
        {children}
      </div>
    </div>
  );
}
