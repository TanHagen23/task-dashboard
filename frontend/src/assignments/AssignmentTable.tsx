import { t } from "../i18n";
import { formatDate } from "../shared/format";
import { Count } from "../shared/ui/Count";
import { StatusBadge } from "./StatusBadge";
import type { Assignment } from "./types";

interface Props {
  items: Assignment[];
  showAssignee: boolean;
  /** На дашборде статус стоит рядом с полоской, в списках — отдельной колонкой. */
  statusBesideProgress?: boolean;
  title?: string;
}

export function AssignmentTable({ items, showAssignee, statusBesideProgress = false, title }: Props) {
  return (
    <div className="card table-card">
      {title && <h2>{title}</h2>}
      <table className="table">
        <thead>
          <tr>
            <th>{t("assignment.title")}</th>
            {showAssignee && <th>{t("assignment.assignee")}</th>}
            <th>{t("assignment.givenByOn")}</th>
            <th>{t("assignment.due")}</th>
            {!statusBesideProgress && <th>{t("assignment.status")}</th>}
            <th>{t("assignment.progress")}</th>
          </tr>
        </thead>
        <tbody>
          {items.map((a) => {
            const progress = (
              <div className="progress">
                <progress max={100} value={a.progress} aria-label={t("assignment.progress")} />
                <span>
                  <Count value={a.progress} />%
                </span>
              </div>
            );
            return (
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
                {!statusBesideProgress && (
                  <td>
                    <StatusBadge assignment={a} />
                  </td>
                )}
                <td data-label={t("assignment.progress")}>
                  {statusBesideProgress ? (
                    <div className="progress-status">
                      {progress}
                      <StatusBadge assignment={a} />
                    </div>
                  ) : (
                    progress
                  )}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
