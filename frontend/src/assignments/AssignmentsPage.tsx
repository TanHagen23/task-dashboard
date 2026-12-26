import { useState } from "react";
import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { useKeptApi } from "../shared/api/useKeptApi";
import { Page } from "../shared/layout/Page";
import { DataTable } from "../shared/ui/DataTable";
import { FilterBar, type ToolbarFilter } from "../shared/ui/FilterBar";
import { Modal } from "../shared/ui/Modal";
import { EmptyState, ErrorState, LoadingState, NoMatchState } from "../shared/ui/State";
import { PostponeForm } from "./AssignmentActions";
import { assignmentColumns, optionsWith, periodDates, RowActions, statusFilter, useListParams, withQuery } from "./AssignmentList";
import { NewAssignmentForm } from "./NewAssignmentForm";
import type { AssignmentListItem, ListFilters } from "./types";

const detailPath = (id: number) => `/assignments/${id}`;
const TABS = ["all", "review", "archive"] as const;

type List = { items: AssignmentListItem[] };

// Поручения для начальника Службы и помощника: «Все», «На проверке», «Архив», поиск по номеру и сути и фильтры:
// статус, ответственный, отдел, проект, срок с … по …. Фильтрует сервер, условия лежат в адресе страницы
// и работают вместе с вкладкой. Действия в строке — по allowed от сервера.
export function AssignmentsPage() {
  const { role } = useUser();
  const view = useListParams(TABS);
  const active = useKeptApi<List>(withQuery("/api/assignments", view.query));
  const archive = useKeptApi<List>(withQuery("/api/assignments/archive", view.query));
  const options = useApi<ListFilters>("/api/assignments/filters");
  const [creating, setCreating] = useState(false);
  // окно «Перенести срок»: поручение остаётся, пока окно доигрывает закрытие
  const [postpone, setPostpone] = useState<{ open: boolean; item?: AssignmentListItem }>({ open: false });

  const reload = () => {
    active.reload();
    archive.reload();
  };

  // создаёт только помощник; сервер проверяет роль сам
  const newButton =
    role === "assistant" ? (
      <button type="button" className="button button-primary" aria-haspopup="dialog" onClick={() => setCreating(true)}>
        {t("action.newAssignment")}
      </button>
    ) : undefined;

  const known = options.status === "ready" ? options.data : { assignees: [], departments: [], projects: [] };
  const filters: ToolbarFilter[] = [
    statusFilter(view),
    {
      id: "assignee",
      label: t("list.assigneeFilter"),
      value: view.assignee,
      options: optionsWith(
        t("list.allAssignees"),
        known.assignees.map((p) => ({ value: String(p.id), label: p.department ? `${p.fullName} · ${p.department}` : p.fullName })),
        view.assignee,
      ),
      onChange: view.setAssignee,
    },
    {
      // отдел из адреса остаётся в списке и тогда, когда у него нет поручений (переход со страницы «Отделы»)
      id: "department",
      label: t("assignment.department"),
      value: view.department,
      options: optionsWith(t("list.allDepartments"), known.departments.map((d) => ({ value: d, label: d })), view.department),
      onChange: view.setDepartment,
    },
    // фильтр по проекту нужен, только когда есть хоть один проект
    ...(known.projects.length > 0 || view.project
      ? [
          {
            id: "project",
            label: t("assignment.project"),
            value: view.project,
            options: optionsWith(t("list.allProjects"), known.projects.map((p) => ({ value: p, label: p })), view.project),
            onChange: view.setProject,
          },
        ]
      : []),
  ];

  const items = active.status === "ready" ? active.data.items : [];
  const review = items.filter((a) => a.status === "in_review");
  const archived = archive.status === "ready" ? archive.data.items : [];
  const shown = view.tab === "archive" ? archive : active;
  const rows = view.tab === "review" ? review : view.tab === "archive" ? archived : items;

  const empty = view.filtered ? (
    <NoMatchState onReset={view.reset} />
  ) : view.tab === "review" ? (
    <EmptyState inline title={t("emptyState.review.title")} hint={t("emptyState.review.hint")} />
  ) : view.tab === "archive" ? (
    <EmptyState inline icon="archive" title={t("emptyState.archive.title")} hint={t("emptyState.archive.hint")} />
  ) : (
    <EmptyState
      inline
      title={t("emptyState.assignments.title")}
      hint={role === "assistant" ? t("emptyState.assignments.hintAssistant") : t("emptyState.assignments.hint")}
      action={newButton}
    />
  );

  return (
    <Page title={t("nav.assignments")} actions={newButton}>
      <FilterBar
        tabsLabel={t("assignmentsPage.tabsLabel")}
        tabs={[
          { id: "all", label: t("assignmentsPage.tabAll"), count: active.status === "ready" ? items.length : undefined },
          { id: "review", label: t("assignmentsPage.tabReview"), count: active.status === "ready" ? review.length : undefined },
          { id: "archive", label: t("assignmentsPage.tabArchive"), count: archive.status === "ready" ? archived.length : undefined },
        ]}
        tab={view.tab}
        onTab={view.setTab}
        search={view.typed}
        onSearch={view.setTyped}
        filters={filters}
        datesLabel={t("list.duePeriod")}
        dates={periodDates(view)}
        onReset={view.reset}
        canReset={view.filtered}
      />
      {shown.status === "loading" && <LoadingState />}
      {shown.status === "error" && <ErrorState onRetry={shown.retry} />}
      {shown.status === "ready" && (
        <div aria-busy={shown.updating} className={shown.updating ? "list-updating" : undefined}>
          <DataTable
            label={t("assignmentsPage.tableLabel")}
            rows={rows}
            rowKey={(a) => a.id}
            rowHref={(a) => detailPath(a.id)}
            empty={empty}
            columns={assignmentColumns({
              detailPath,
              department: true,
              evidence: view.tab === "review",
              actions: (a) => (
                <RowActions
                  a={a}
                  detailPath={detailPath}
                  onPostpone={(item) => setPostpone({ open: true, item })}
                  onChanged={reload}
                />
              ),
            })}
          />
        </div>
      )}
      {role === "assistant" && (
        <Modal open={creating} title={t("newAssignment.title")} onClose={() => setCreating(false)}>
          <NewAssignmentForm
            onDone={() => {
              setCreating(false);
              reload();
            }}
            onCancel={() => setCreating(false)}
          />
        </Modal>
      )}
      {postpone.item && (
        <Modal open={postpone.open} title={t("action.postpone")} onClose={() => setPostpone((p) => ({ ...p, open: false }))}>
          <PostponeForm
            id={postpone.item.id}
            current={postpone.item.dueOn}
            onDone={() => {
              setPostpone((p) => ({ ...p, open: false }));
              reload();
            }}
            onFailed={reload}
            onCancel={() => setPostpone((p) => ({ ...p, open: false }))}
          />
        </Modal>
      )}
    </Page>
  );
}
