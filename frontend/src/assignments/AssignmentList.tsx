import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { formatDate } from "../shared/format";
import { StatusBadge } from "./StatusBadge";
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
  return (
    <div className="card table-card">
      <table className="table">
        <thead>
          <tr>
            <th>{t("assignment.title")}</th>
            {showAssignee && <th>{t("assignment.assignee")}</th>}
            <th>{t("assignment.givenByOn")}</th>
            <th>{t("assignment.due")}</th>
            <th>{t("assignment.status")}</th>
            <th>{t("assignment.progress")}</th>
          </tr>
        </thead>
        <tbody>
          {items.map((a) => (
            <tr key={a.id}>
              <td>
                <small>{a.number}</small>
                {a.title}
              </td>
              {showAssignee && (
                <td data-label={t("assignment.assignee")}>
                  {a.assignee}
                  <small>{a.department}</small>
                </td>
              )}
              <td data-label={t("assignment.givenByOn")}>
                {a.givenBy}
                <small>{formatDate(a.givenOn)}</small>
              </td>
              <td data-label={t("assignment.due")} className={a.overdue ? "nowrap overdue-date" : "nowrap"}>
                {formatDate(a.dueOn)}
              </td>
              <td>
                <StatusBadge assignment={a} />
              </td>
              <td data-label={t("assignment.progress")}>
                <div className="progress">
                  <progress max={100} value={a.progress} aria-label={t("assignment.progress")} />
                  <span>{a.progress}%</span>
                </div>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
