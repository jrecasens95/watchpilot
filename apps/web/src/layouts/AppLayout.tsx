import type { PropsWithChildren } from "react";
import { NavLink } from "react-router-dom";
import { BrainCircuit, Clapperboard, Film, LayoutDashboard, Settings, Sparkles, Tv } from "lucide-react";
import { languages, type TranslationKey, useI18n } from "../i18n";

const navItems = [
  { to: "/", labelKey: "nav.dashboard", icon: LayoutDashboard },
  { to: "/ai", labelKey: "nav.ai", icon: BrainCircuit },
  { to: "/recommendations", labelKey: "nav.recommendations", icon: Sparkles },
  { to: "/movies", labelKey: "nav.movies", icon: Film },
  { to: "/shows", labelKey: "nav.shows", icon: Tv },
  { to: "/settings", labelKey: "nav.settings", icon: Settings }
] satisfies Array<{ to: string; labelKey: TranslationKey; icon: typeof LayoutDashboard }>;

export function AppLayout({ children }: PropsWithChildren) {
  const { language, setLanguage, t } = useI18n();

  return (
    <div className="min-h-screen bg-[#0f172a] text-slate-100">
      <aside className="fixed inset-x-0 top-0 z-20 border-b border-slate-800 bg-slate-950/95 px-4 py-3 backdrop-blur lg:inset-y-0 lg:right-auto lg:w-72 lg:border-b-0 lg:border-r lg:px-5 lg:py-6">
        <div className="flex items-center gap-3">
          <div className="rounded-lg bg-cyan-400/10 p-2 text-cyan-200">
            <Clapperboard className="h-6 w-6" />
          </div>
          <div>
            <p className="text-lg font-semibold text-white">WatchPilot</p>
            <p className="text-xs text-slate-500">{t("app.tagline")}</p>
          </div>
        </div>
        <label className="mt-4 block">
          <span className="sr-only">{t("language.label")}</span>
          <select
            className="form-control h-10 text-sm"
            value={language}
            onChange={(event) => setLanguage(event.target.value as typeof language)}
            aria-label={t("language.label")}
          >
            {languages.map((item) => (
              <option key={item.code} value={item.code}>
                {item.label}
              </option>
            ))}
          </select>
        </label>
        <nav className="mt-4 flex gap-2 overflow-x-auto lg:mt-8 lg:flex-col lg:overflow-visible">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.to === "/"}
              className={({ isActive }) =>
                `flex min-w-fit items-center gap-3 rounded-lg px-3 py-2 text-sm transition ${
                  isActive ? "bg-cyan-400/10 text-cyan-100" : "text-slate-400 hover:bg-slate-900 hover:text-slate-100"
                }`
              }
            >
              <item.icon className="h-4 w-4" />
              {t(item.labelKey)}
            </NavLink>
          ))}
        </nav>
      </aside>
      <main className="mx-auto max-w-7xl px-4 pb-10 pt-32 sm:px-6 lg:ml-72 lg:px-8 lg:pt-8">{children}</main>
    </div>
  );
}
