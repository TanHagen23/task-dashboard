import { t } from "../i18n";
import { Page } from "../shared/layout/Page";

// Проектов в БД пока нет, поэтому только пустое состояние.
export function ProjectsPage() {
  return (
    <Page title={t("nav.projects")}>
      <p className="card muted">{t("project.empty")}</p>
    </Page>
  );
}
