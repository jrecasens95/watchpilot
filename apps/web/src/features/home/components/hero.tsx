import { useI18n } from "../../../i18n";

export function Hero() {
  const { t } = useI18n();

  return (
    <section>
      <p className="eyebrow">WatchPilot</p>
      <h1>{t("home.heroTitle")}</h1>
      <p className="hero-copy">{t("home.heroCopy")}</p>
    </section>
  );
}
