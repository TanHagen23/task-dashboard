import { t } from "../i18n";
import { PageHeader } from "../shared/ui/PageHeader";
import { AssignmentList } from "./AssignmentList";

export function AssignmentsPage() {
  return (
    <>
      <PageHeader title={t("nav.assignments")} />
      <AssignmentList source="/api/assignments" showAssignee />
    </>
  );
}
