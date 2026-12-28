import { useEffect } from "react";
import { Link } from "react-router";
import { t, tryT } from "../i18n";
import { changedFields, changesWithValues, hasValues } from "../projects/changes";
import type { ProjectChange } from "../projects/types";
import { eventLines } from "../users/events";
import type { UserEvent } from "../users/types";
import { formatDate, formatDateTime } from "../shared/format";
import { Page } from "../shared/layout/Page";
import { DataTable, type Column } from "../shared/ui/DataTable";
import { FilterBar } from "../shared/ui/FilterBar";
import { Pagination } from "../shared/ui/Pagination";
import { EmptyState, ErrorState, LoadingState, NoMatchState } from "../shared/ui/State";
import type { JournalEntry } from "./types";
import { useJournal } from "./useJournal";
import { useJournalParams } from "./useJournalParams";
import "./journal.css";

const detailPath = (e: JournalEntry) => `/assignments/${e.assignmentId}`;
const projectPath = (e: JournalEntry) => `/projects/${e.projectId}`;
const rowPath = (e: JournalEntry) => (e.assignmentId ? detailPath(e) : e.projectId ? projectPath(e) : undefined);

const projectName = (v: unknown) => (typeof v === "string" && v ? `«${v}»` : t("journal.noProject"));

/** Подробности события одной строкой: прогресс, срок, причина, файл. */
export function entryDetails(e: JournalEntry): { text?: string; reason?: string } {
  const d = e.details;
  switch (e.action) {
    case "order_progress_changed":
      return { text: `${String(d.from)}% → ${String(d.to)}%` };
    case "order_deadline_changed":
      return { text: `${formatDate(String(d.from))} → ${formatDate(String(d.to))}`, reason: String(d.reason ?? "") };
    case "order_returned":
      return { reason: String(d.reason ?? "") };
    case "order_submitted":
      return { text: typeof d.file === "string" ? `${t("journal.file")}: ${d.file}` : undefined };
    case "order_accepted":
      return { text: d.implicit ? t("journal.implicit") : undefined };
    case "order_created":
      return { text: typeof d.project === "string" && d.project ? t("journal.inProject", { project: d.project }) : undefined };
    case "order_project_changed":
      return { text: `${projectName(d.from)} → ${projectName(d.to)}` };
    case "project_updated": {
      const changes = Array.isArray(d.changes) ? (d.changes as ProjectChange[]) : [];
      if (!changes.length) return {};
      // новые записи несут «было → стало»; у старых только поля, их показываем как раньше
      return { text: hasValues(changes) ? changesWithValues(changes) : t("journal.changed", { fields: changedFields(changes) }) };
    }
    case "user_created":
    case "user_updated": {
      // роль и отдел новой записи, «было → стало» у правки; пароля в записях нет
      const lines = eventLines({ action: e.action, details: d as UserEvent["details"] });
      return lines.length ? { text: lines.join("; ") } : {};
    }
  }
  return {};
}

/** Подпись роли в журнале: исполнитель здесь — начальник отдела; остальные как везде. */
const actorRoleLabel = (role: JournalEntry["actorRole"]) => tryT(`journal.actorRole.${role}`) ?? t(`role.${role}`);

const actionLabel = (action: string) => tryT(`journalAction.${action}`) ?? action;

function columns(): Column<JournalEntry>[] {
  return [
    { key: "at", header: t("journal.when"), className: "col-fit", cell: (e) => formatDateTime(e.at) },
    {
      key: "actor",
      header: t("journal.who"),
      className: "col-who",
      cell: (e) => (
        <span className="cell-stack">
          {e.actor}
          <small>{actorRoleLabel(e.actorRole)}</small>
        </span>
      ),
    },
    {
      key: "action",
      header: t("journal.action"),
      className: "col-fit",
      cell: (e) => <span className={`journal-action journal-action-${e.action}`}>{actionLabel(e.action)}</span>,
    },
    {
      key: "assignment",
      header: t("journal.assignment"),
      label: null,
      className: "col-title",
      cell: (e) =>
        e.assignmentId ? (
          <>
            <Link className="cell-title" to={detailPath(e)}>
              <span className="journal-number">{e.number}</span> {e.title}
            </Link>
            {e.archived && <small className="muted">{t("journal.archivedMark")}</small>}
          </>
        ) : e.projectId ? (
          <>
            <Link className="cell-title" to={projectPath(e)}>
              {e.project}
            </Link>
            <small className="muted">{t("journal.projectMark")}</small>
          </>
        ) : e.userId ? (
          // начальнику и помощнику страница пользователя недоступна: имя без ссылки
          <>
            <span className="journal-user">{e.user}</span>
            <small className="muted">{t("journal.userMark")}</small>
          </>
        ) : (
          "—"
        ),
    },
    {
      key: "details",
      header: t("journal.details"),
      className: "col-details",
      cell: (e) => {
        const { text, reason } = entryDetails(e);
        if (!text && !reason) return <span className="muted">—</span>;
        return (
          <span className="cell-stack">
            {text && (
              <span className="journal-text" title={text}>
                {text}
              </span>
            )}
            {reason && (
              <small title={reason}>
                {t("journal.reason")}: {reason}
              </small>
            )}
          </span>
        );
      },
    },
  ];
}

// Журнал действий для начальника Службы и помощника: все события по поручениям, новые сверху.
// Только чтение; фильтры, поиск и страница — в адресе, всё считает сервер.
export function JournalPage() {
  const view = useJournalParams();
  const { state, retry } = useJournal(view.query);
  const data = state.status === "ready" ? state.data : null;
  const servedPage = data?.page;
  const { page: urlPage, syncPage } = view;
  useEffect(() => {
    if (servedPage && servedPage !== urlPage) syncPage(servedPage);
    // syncPage собирается заново на каждый рендер, а нужны только номера страниц
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [servedPage, urlPage]);

  const empty = view.filtered ? (
    <NoMatchState onReset={view.reset} />
  ) : (
    <EmptyState inline title={t("emptyState.journal.title")} hint={t("emptyState.journal.hint")} />
  );

  return (
    <Page title={t("journal.title")} subtitle={t("journal.subtitle")}>
      <FilterBar
        search={view.typed}
        onSearch={view.setTyped}
        searchPlaceholder={t("journal.searchPlaceholder")}
        filters={[
          {
            id: "action",
            label: t("journal.actionFilter"),
            value: view.action,
            options: [
              { value: "", label: t("journal.allActions") },
              ...(data?.actions ?? (view.action ? [view.action] : [])).map((a) => ({ value: a, label: actionLabel(a) })),
            ],
            onChange: view.setAction,
          },
          {
            id: "executor",
            label: t("journal.executorFilter"),
            value: view.executor,
            options: [
              { value: "", label: t("journal.allExecutors") },
              ...(data?.executors ?? []).map((p) => ({
                value: String(p.id),
                label: p.department ? `${p.department} · ${p.fullName}` : p.fullName,
              })),
            ],
            onChange: view.setExecutor,
          },
        ]}
        datesLabel={t("journal.period")}
        dates={[
          { id: "from", label: t("journal.from"), value: view.from, max: view.to || undefined, onChange: view.setFrom },
          { id: "to", label: t("journal.to"), value: view.to, min: view.from || undefined, onChange: view.setTo },
        ]}
        onReset={view.reset}
        canReset={view.filtered}
      />
      {state.status === "loading" && <LoadingState />}
      {state.status === "error" && <ErrorState onRetry={retry} />}
      {state.status === "ready" && (
        <div className={state.updating ? "journal-body journal-updating" : "journal-body"} aria-busy={state.updating}>
          <DataTable
            label={t("journal.tableLabel")}
            rows={state.data.items}
            rowKey={(e) => e.id}
            rowHref={rowPath}
            empty={state.data.total > 0 ? undefined : empty}
            columns={columns()}
          />
          <Pagination page={state.data.page} pageSize={state.data.pageSize} total={state.data.total} onPage={view.setPage} />
        </div>
      )}
    </Page>
  );
}
