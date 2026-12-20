import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { AssignmentTable } from "./AssignmentTable";
import type { Assignment } from "./types";

interface Props {
  source: "/api/assignments" | "/api/my/assignments";
  showAssignee: boolean;
}

export function AssignmentList({ source, showAssignee }: Props) {
  const list = useApi<{ items: Assignment[] }>(source);

  if (list.status === "loading") {
    return <p className="muted">{t("common.loading")}</p>;
  }
  if (list.status === "error") {
    return (
      <div className="card state-card" role="alert">
        <p className="alert">{t("common.loadError")}</p>
        <button type="button" className="button" onClick={list.retry}>
          {t("common.retry")}
        </button>
      </div>
    );
  }
  const { items } = list.data;
  if (items.length === 0) {
    return <p className="card muted">{t("assignment.empty")}</p>;
  }
  return <AssignmentTable items={items} showAssignee={showAssignee} />;
}
