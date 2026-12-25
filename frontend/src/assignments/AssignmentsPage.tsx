import { useState } from "react";
import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Page } from "../shared/layout/Page";
import { DataTable } from "../shared/ui/DataTable";
import { ListToolbar } from "../shared/ui/ListToolbar";
import { Loaded } from "../shared/ui/Loaded";
import { Modal } from "../shared/ui/Modal";
import { EmptyState, NoMatchState } from "../shared/ui/State";
import { PostponeForm } from "./AssignmentActions";
import { assignmentColumns, departmentsOf, matches, projectsOf, RowActions, useListParams } from "./AssignmentList";
import { NewAssignmentForm } from "./NewAssignmentForm";
import type { AssignmentListItem } from "./types";

const detailPath = (id: number) => `/assignments/${id}`;
const TABS = ["all", "review", "archive"] as const;

type List = { items: AssignmentListItem[] };

// Поручения для начальника Службы и помощника: «Все», «На проверке», «Архив»,
// поиск по номеру и сути, фильтр по отделу. Действия в строке — по allowed от сервера.
export function AssignmentsPage() {
  const { role } = useUser();
  const active = useApi<List>("/api/assignments");
  const archive = useApi<List>("/api/assignments/archive");
  const view = useListParams(TABS);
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

  return (
    <Page title={t("nav.assignments")} actions={newButton}>
      <Loaded query={active}>
        {({ items }) => {
          const archived = archive.status === "ready" ? archive.data.items : [];
          const fits = (list: AssignmentListItem[]) => list.filter((a) => matches(a, view.query, view.department, view.project));
          const all = fits(items);
          const review = all.filter((a) => a.status === "in_review");
          const inArchive = fits(archived);
          const rows = view.tab === "review" ? review : view.tab === "archive" ? inArchive : all;
          const filtered = Boolean(view.query || view.department || view.project);
          // отдел из адреса остаётся в списке и тогда, когда у него нет поручений (переход со страницы «Отделы»)
          const known = departmentsOf([items, archived]);
          const departments = view.department && !known.includes(view.department) ? [...known, view.department] : known;
          const knownProjects = projectsOf([items, archived]);
          const projects = view.project && !knownProjects.includes(view.project) ? [...knownProjects, view.project] : knownProjects;

          const empty = filtered ? (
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
            <>
              <ListToolbar
                tabsLabel={t("assignmentsPage.tabsLabel")}
                tabs={[
                  { id: "all", label: t("assignmentsPage.tabAll"), count: all.length },
                  { id: "review", label: t("assignmentsPage.tabReview"), count: review.length },
                  {
                    id: "archive",
                    label: t("assignmentsPage.tabArchive"),
                    count: archive.status === "ready" ? inArchive.length : undefined,
                  },
                ]}
                tab={view.tab}
                onTab={view.setTab}
                search={view.query}
                onSearch={view.setQuery}
                filters={[
                  {
                    id: "department",
                    label: t("assignment.department"),
                    value: view.department,
                    options: [{ value: "", label: t("list.allDepartments") }, ...departments.map((d) => ({ value: d, label: d }))],
                    onChange: view.setDepartment,
                  },
                  // фильтр по проекту нужен, только когда есть хоть один проект
                  ...(projects.length > 0
                    ? [
                        {
                          id: "project",
                          label: t("assignment.project"),
                          value: view.project,
                          options: [{ value: "", label: t("list.allProjects") }, ...projects.map((p) => ({ value: p, label: p }))],
                          onChange: view.setProject,
                        },
                      ]
                    : []),
                ]}
              />
              {view.tab === "archive" && archive.status !== "ready" ? (
                <Loaded query={archive}>{() => null}</Loaded>
              ) : (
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
              )}
            </>
          );
        }}
      </Loaded>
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
