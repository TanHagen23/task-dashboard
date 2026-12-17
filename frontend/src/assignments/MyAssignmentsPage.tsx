import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { PageHeader } from "../shared/ui/PageHeader";
import { AssignmentList } from "./AssignmentList";

export function MyAssignmentsPage() {
  const { department } = useUser();
  return (
    <>
      <PageHeader
        title={t("myAssignments.title")}
        subtitle={department && `${t("myAssignments.responsible")}: ${department}`}
      />
      <AssignmentList source="/api/my/assignments" showAssignee={false} />
      <p className="muted">{t("myAssignments.footnote")}</p>
    </>
  );
}
