import { t } from "../i18n";
import { PageHeader } from "../shared/ui/PageHeader";

// Проектов в БД пока нет, поэтому только пустое состояние.
export function ProjectsPage() {
  return (
    <>
      <PageHeader title={t("nav.projects")} />
      <p className="card muted">{t("project.empty")}</p>
    </>
  );
}
