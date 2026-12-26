import type { KeyboardEvent, MouseEvent, ReactNode } from "react";
import { Link, useNavigate } from "react-router";
import { t } from "../i18n";
import { formatDate, ruPlural } from "../shared/format";
import { Count } from "../shared/ui/Count";
import { DueDate } from "./DueDate";
import { StatusBadge } from "./StatusBadge";
import type { Assignment } from "./types";
import "./assignments.css";

interface Props {
  items: Assignment[];
  showAssignee: boolean;
  /** На дашборде статус стоит рядом с полоской, в списках — отдельной колонкой. */
  statusBesideProgress?: boolean;
  title?: string;
  /** Куда ведёт строка: карточка поручения. Без него строки не кликаются. */
  detailPath?: (id: number) => string;
  /** Выделить новые поручения (список исполнителя). */
  highlightNew?: boolean;
  /** Показать начало текста-доказательства под названием (вкладка «На проверке»). */
  showEvidence?: boolean;
  /** Своя последняя колонка, например «Обновить статус». */
  extraColumn?: { header: string; render: (a: Assignment) => ReactNode };
  /** Строка под таблицей внутри карточки, например ссылка «Все поручения». */
  footer?: ReactNode;
}

export function deadlineNote(a: Assignment): string | null {
  if (a.deadlineChanges <= 0) return null;
  const times = ruPlural(a.deadlineChanges, t("assignment.times.one"), t("assignment.times.few"), t("assignment.times.many"));
  return t("assignment.deadlineChanged", { n: a.deadlineChanges, times });
}

export function AssignmentTable({
  items,
  showAssignee,
  statusBesideProgress = false,
  title,
  detailPath,
  highlightNew = false,
  showEvidence = false,
  extraColumn,
  footer,
}: Props) {
  const navigate = useNavigate();

  // Клик по любому месту строки открывает карточку, кроме ссылок и кнопок внутри неё.
  const open = (e: MouseEvent<HTMLTableRowElement>, a: Assignment) => {
    if (!detailPath || (e.target as HTMLElement).closest("a, button")) return;
    navigate(detailPath(a.id));
  };
  const openByKey = (e: KeyboardEvent<HTMLTableRowElement>, a: Assignment) => {
    if (detailPath && e.target === e.currentTarget && e.key === "Enter") navigate(detailPath(a.id));
  };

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
            {extraColumn && <th>{extraColumn.header}</th>}
          </tr>
        </thead>
        <tbody>
          {items.map((a) => {
            const progress = (
              <div className="progress">
                <progress max={100} value={a.progress} aria-label={t("assignment.progress")} role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={a.progress} />
                <span>
                  <Count value={a.progress} />%
                </span>
              </div>
            );
            const note = deadlineNote(a);
            const classes = [detailPath && "row-link", highlightNew && a.status === "new" && "row-new"].filter(Boolean);
            return (
              <tr
                key={a.id}
                className={classes.join(" ") || undefined}
                onClick={(e) => open(e, a)}
                onKeyDown={(e) => openByKey(e, a)}
                tabIndex={detailPath ? 0 : undefined}
              >
                <td>
                  <small>{a.number}</small>
                  {detailPath ? (
                    <Link className="row-title" to={detailPath(a.id)}>
                      {a.title}
                    </Link>
                  ) : (
                    a.title
                  )}
                  {showEvidence && a.evidence && (
                    <p className="evidence-quote">
                      <span>{t("assignment.reviewEvidence")}:</span> {a.evidence}
                    </p>
                  )}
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
                <td data-label={t("assignment.due")} className="nowrap">
                  <DueDate a={a} note={note} />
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
                {extraColumn && <td>{extraColumn.render(a)}</td>}
              </tr>
            );
          })}
        </tbody>
      </table>
      {footer}
    </div>
  );
}
