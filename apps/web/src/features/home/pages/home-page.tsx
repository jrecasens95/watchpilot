import { Hero } from "../components";
import { FeatureShell } from "../../../shared/components";
import { useDocumentTitle } from "../../../shared/hooks";
import { useI18n } from "../../../i18n";

export function HomePage() {
  const { t } = useI18n();

  useDocumentTitle("watchpilot");

  return (
    <FeatureShell>
      <Hero />
      <section className="card-grid">
        <article className="card">
          <h2>{t("home.featureStructureTitle")}</h2>
          <p>{t("home.featureStructureCopy")}</p>
        </article>
        <article className="card">
          <h2>{t("home.publicApiTitle")}</h2>
          <p>{t("home.publicApiCopy")}</p>
        </article>
      </section>
    </FeatureShell>
  );
}
