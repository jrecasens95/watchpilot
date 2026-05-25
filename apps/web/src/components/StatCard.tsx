import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

type StatCardProps = {
  icon: LucideIcon;
  label: string;
  value: ReactNode;
  detail?: string;
};

export function StatCard({ icon: Icon, label, value, detail }: StatCardProps) {
  return (
    <article className="rounded-lg border border-slate-800 bg-slate-900/80 p-5">
      <div className="flex items-center justify-between gap-4">
        <div>
          <p className="text-sm text-slate-400">{label}</p>
          <p className="mt-2 text-3xl font-semibold text-white">{value}</p>
        </div>
        <div className="rounded-lg bg-cyan-400/10 p-3 text-cyan-200">
          <Icon className="h-6 w-6" />
        </div>
      </div>
      {detail ? <p className="mt-4 text-sm text-slate-500">{detail}</p> : null}
    </article>
  );
}
