import { useState, type ReactNode } from "react";
import { Link, useSearchParams } from "react-router";
import { useUser } from "../auth/AuthContext";
import { DueDate } from "../assignments/DueDate";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Page } from "../shared/layout/Page";
import { Count } from "../shared/ui/Count";
import { DataTable, type Column } from "../shared/ui/DataTable";
import { Icon } from "../shared/ui/Icon";
import { ListToolbar } from "../shared/ui/ListToolbar";
import { Loaded } from "../shared/ui/Loaded";
import { Modal } from "../shared/ui/Modal";
import { EmptyState, NoMatchState } from "../shared/ui/State";
import { ProjectForm } from "./ProjectForm";
import { ProjectProgress, ProjectStatusBadge } from "./parts";
import { PROJECT_STATUSES, type Project, type ProjectStatus } from "./types";
import "./projects.css";

const detailPath = (p: Project) => `/projects/${p.id}`;

const normalize = (s: string) => s.toLocaleLowerCase("ru").replaceAll("ё", "е").trim();

/** Поиск по названию, компании, договору, этапу и отделу; фильтр по статусу. Работают вместе. */
function matches(p: Project, query: string, status: string): boolean {
  if (status && p.status !== status) return false;
  const q = normalize(query);
  return !q || [p.name, p.partner, p.contract, p.stage, p.department ?? ""].some((v) => normalize(v).includes(q));
}

/** Поиск и статус живут в адресе (?q=&status=): после карточки «назад» возвращает к тому же виду. */
function useProjectParams() {
  const [params, setParams] = useSearchParams();
  const raw = params.get("status") ?? "";
  const status: ProjectStatus | "" = (PROJECT_STATUSES as readonly string[]).includes(raw) ? (raw as ProjectStatus) : "";
  const set = (key: string, value: string) =>
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (value) next.set(key, value);
        else next.delete(key);
        return next;
      },
      { replace: true }, // ввод в поиске не плодит записи в истории браузера
    );
  return {
    query: params.get("q") ?? "",
    status,
    setQuery: (v: string) => set("q", v),
    setStatus: (v: string) => set("status", v),
    reset: () => setParams(new URLSearchParams(), { replace: true }),
  };
}

function columns(actions: (p: Project) => ReactNode): Column<Project>[] {
  return [
    {
      key: "name",
      header: t("project.shortName"),
      label: null,
      className: "col-title",
      cell: (p) => (
        <span className="cell-stack">
          <Link className="cell-title" to={detailPath(p)}>
            {p.name}
          </Link>
          <small title={t("project.stage")}>{p.stage}</small>
        </span>
      ),
    },
    {
      key: "partner",
      header: t("project.partnerShort"),
      className: "col-partner",
      // договор мелко под компанией: отдельная колонка не помещалась на 1280
      cell: (p) => (
        <>
          {p.partner}
          <small className="project-contract" title={t("project.contract")}>
            {p.contract}
          </small>
        </>
      ),
    },
    {
      key: "department",
      header: t("project.departmentShort"),
      className: "col-department",
      cell: (p) =>
        p.department ? (
          <span className="cell-department" title={p.department}>
            {p.department}
          </span>
        ) : (
          <span className="muted">—</span>
        ),
    },
    {
      // статус и полоса исполнения в одной колонке: восемь отдельных колонок не помещались на 1280
      key: "status",
      header: t("project.status"),
      className: "col-status",
      cell: (p) => (
        <span className="cell-stack">
          <ProjectStatusBadge status={p.status} />
          <ProjectProgress value={p.progress} />
        </span>
      ),
    },
    {
      key: "endOn",
      header: t("project.endOn"),
      className: "col-fit",
      cell: (p) => (p.endOn ? <DueDate a={{ dueOn: p.endOn, deadline: p.deadline }} /> : <span className="muted">—</span>),
    },
    {
      key: "assignments",
      header: t("project.assignments"),
      className: "col-count",
      cell: (p) =>
        p.assignments > 0 ? <Count value={p.assignments} /> : <span className="muted">{t("project.noAssignments")}</span>,
    },
    { key: "actions", header: t("rowAction.column"), label: null, className: "col-actions", cell: actions },
  ];
}

// Проекты для начальника Службы и помощника. Сначала риск и задержка, завершённые в конце.
// Создаёт и правит только помощник (окно); сервер проверяет роль сам, иконка «Изменить» — по allowed от сервера.
export function ProjectsPage() {
  const { role } = useUser();
  const list = useApi<{ items: Project[] }>("/api/projects");
  const view = useProjectParams();
  const [dialog, setDialog] = useState<{ open: boolean; project?: Project }>({ open: false });
  const close = () => setDialog((d) => ({ ...d, open: false }));

  const newButton =
    role === "assistant" ? (
      <button type="button" className="button button-primary" aria-haspopup="dialog" onClick={() => setDialog({ open: true })}>
        {t("action.newProject")}
      </button>
    ) : undefined;

  const rowActions = (p: Project) => {
    const label = (action: string) => t("rowAction.label", { action, number: p.name });
    return (
      <span className="row-actions">
        <Link className="icon-button" to={detailPath(p)} title={t("rowAction.open")} aria-label={label(t("rowAction.open"))}>
          <Icon name="eye" />
        </Link>
        {p.allowed.includes("project_edit") && (
          <button
            type="button"
            className="icon-button"
            title={t("rowAction.edit")}
            aria-label={label(t("rowAction.edit"))}
            aria-haspopup="dialog"
            onClick={() => setDialog({ open: true, project: p })}
          >
            <Icon name="edit" />
          </button>
        )}
      </span>
    );
  };

  return (
    <Page title={t("project.title")} subtitle={t("project.subtitle")} actions={newButton}>
      <Loaded query={list}>
        {({ items }) => {
          const rows = items.filter((p) => matches(p, view.query, view.status));
          const filtered = Boolean(view.query || view.status);
          return (
            <>
              <ListToolbar
                search={view.query}
                onSearch={view.setQuery}
                searchPlaceholder={t("project.searchPlaceholder")}
                filters={[
                  {
                    id: "status",
                    label: t("project.statusFilter"),
                    value: view.status,
                    options: [
                      { value: "", label: t("project.allStatuses") },
                      ...PROJECT_STATUSES.map((s) => ({ value: s, label: t(`projectStatus.${s}`) })),
                    ],
                    onChange: view.setStatus,
                  },
                ]}
              />
              <DataTable
                label={t("project.tableLabel")}
                rows={rows}
                rowKey={(p) => p.id}
                rowHref={detailPath}
                empty={
                  filtered ? (
                    <NoMatchState onReset={view.reset} />
                  ) : (
                    <EmptyState
                      inline
                      title={t("emptyState.projects.title")}
                      hint={role === "assistant" ? t("emptyState.projects.hintAssistant") : t("emptyState.projects.hint")}
                      action={newButton}
                    />
                  )
                }
                columns={columns(rowActions)}
              />
            </>
          );
        }}
      </Loaded>
      <Modal
        open={dialog.open}
        title={dialog.project ? t("project.editTitle") : t("project.createTitle")}
        onClose={close}
      >
        <ProjectForm
          project={dialog.project}
          onDone={() => {
            close();
            list.reload();
          }}
          onCancel={close}
        />
      </Modal>
    </Page>
  );
}
