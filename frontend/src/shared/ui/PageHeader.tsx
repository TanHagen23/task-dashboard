import { t } from "../../i18n";

export function PageHeader({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <header className="page-header">
      <div>
        <h1>{title}</h1>
        {subtitle && <p className="muted">{subtitle}</p>}
      </div>
      <span className="sample-badge">{t("app.sampleBadge")}</span>
    </header>
  );
}
