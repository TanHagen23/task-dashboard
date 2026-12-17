import { AssignmentList } from "../assignments/AssignmentList";
import { t } from "../i18n";
import { PageHeader } from "../shared/ui/PageHeader";

export function DashboardPage() {
  return (
    <>
      <PageHeader title={t("nav.dashboard")} subtitle={t("app.org")} />
      <h2>{t("dashboard.assignmentsTable")}</h2>
      <AssignmentList source="/api/assignments" showAssignee />
    </>
  );
}
