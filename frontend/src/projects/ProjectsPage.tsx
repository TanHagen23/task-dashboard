import { useState, type ReactNode } from "react";
import { Link } from "react-router";
import { putParam, useQueryParams } from "../shared/router/useQueryParams";
import { useUser } from "../auth/AuthContext";
import { DueDate } from "../assignments/DueDate";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Page } from "../shared/layout/Page";
import { formatDate } from "../shared/format";
import { Count } from "../shared/ui/Count";
import { DataTable, type Column } from "../shared/ui/DataTable";
import { Icon } from "../shared/ui/Icon";
import { FilterBar } from "../shared/ui/FilterBar";
import { Loaded } from "../shared/ui/Loaded";
import { Modal } from "../shared/ui/Modal";
import { EmptyState, NoMatchState } from "../shared/ui/State";
import { ProjectForm } from "./ProjectForm";
import { ProjectProgress, ProjectStatusBadge, responsibleOf } from "./parts";
import { PROJECT_STATUSES, type Project, type ProjectStatus } from "./types";
import "./projects.css";

const detailPath = (p: Project) => `/projects/${p.id}`;

const normalize = (s: string) => s.toLocaleLowerCase("ru").replaceAll("ё", "е").trim();

/** Поиск по названию, компании, договору, этапу, отделу и ответственному; фильтры по статусу и компании. Работают вместе. */
function matches(p: Project, query: string, status: string, partner: string): boolean {
  if (status && p.status !== status) return false;
  if (partner && p.partner !== partner) return false;
  const q = normalize(query);
  return !q || [p.name, p.partner, p.contract, p.stage, p.department ?? "", p.head ?? ""].some((v) => normalize(v).includes(q));
}

/** Поиск, статус и компания живут в адресе (?q=&status=&partner=): после карточки «назад» возвращает к тому же виду. */
function useProjectParams() {
  const { params, update } = useQueryParams();
  const raw = params.get("status") ?? "";
  const status: ProjectStatus | "" = (PROJECT_STATUSES as readonly string[]).includes(raw) ? (raw as ProjectStatus) : "";
  // ввод в поиске не плодит записи в истории браузера
  const set = (key: string, value: string) => update((next) => putParam(next, key, value), true);
  return {
    query: params.get("q") ?? "",
    status,
    partner: params.get("partner") ?? "",
    setQuery: (v: string) => set("q", v),
    setStatus: (v: string) => set("status", v),
    setPartner: (v: string) => set("partner", v),
    reset: () =>
      update((next) => {
        for (const k of [...next.keys()]) next.delete(k);
      }, true),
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
      className: "col-partner col-tight",
      // договор мелко под компанией: отдельная колонка не помещалась на 1280
      cell: (p) => (
        <span className="cell-stack">
          {p.partner}
          <small className="project-contract" title={t("project.contract")}>
            {p.contract}
          </small>
          {p.contractUntil && (
            <small className="project-contract" title={t("project.contractUntil")}>
              {t("project.contractUntilShort", { date: formatDate(p.contractUntil) })}
            </small>
          )}
        </span>
      ),
    },
    {
      key: "responsible",
      header: t("project.headShort"),
      className: "col-responsible col-tight",
      // начальник отдела, под ним отдел мелко (в подсказке то же целиком, как «начальник · отдел»)
      cell: (p) =>
        p.head || p.department ? (
          <span className="cell-stack" title={responsibleOf(p)}>
            {p.head && <span>{p.head}</span>}
            {p.department && <small className="cell-department">{p.department}</small>}
          </span>
        ) : (
          <span className="muted">—</span>
        ),
    },
    {
      // статус и полоса исполнения в одной колонке: восемь отдельных колонок не помещались на 1280
      key: "status",
      header: t("project.status"),
      className: "col-status col-tight",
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
      className: "col-fit col-tight",
      cell: (p) => (p.endOn ? <DueDate a={{ dueOn: p.endOn, deadline: p.deadline }} /> : <span className="muted">—</span>),
    },
    {
      // дата последнего изменения проекта (по журналу); время в карточке
      key: "updatedAt",
      header: t("project.lastUpdate"),
      label: t("project.lastUpdateShort"),
      className: "col-fit col-updated col-tight",
      cell: (p) => formatDate(p.updatedAt.slice(0, 10)),
    },
    {
      key: "assignments",
      header: t("project.assignments"),
      className: "col-count col-tight",
      cell: (p) =>
        p.assignments > 0 ? <Count value={p.assignments} /> : <span className="muted">{t("project.noAssignments")}</span>,
    },
    { key: "actions", header: t("rowAction.column"), label: null, className: "col-actions col-tight", cell: actions },
  ];
}

// Проекты для начальника Службы и помощника. Сначала риск и задержка, завершённые в конце.
// Создаёт и правит только помощник (окно); сервер проверяет роль сам, иконка «Изменить» — по allowed от сервера.
export function ProjectsPage() {
  const { role } = useUser();
  const list = useApi<{ items: Project[] }>("/api/projects", { live: true });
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
          const rows = items.filter((p) => matches(p, view.query, view.status, view.partner));
          const filtered = Boolean(view.query || view.status || view.partner);
          // компании из самих проектов; выбранная из адреса остаётся в списке, даже если такой компании уже нет
          const partners = [...new Set(items.map((p) => p.partner).filter(Boolean))].sort((a, b) => a.localeCompare(b, "ru"));
          if (view.partner && !partners.includes(view.partner)) partners.push(view.partner);
          return (
            <>
              <FilterBar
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
                  {
                    id: "partner",
                    label: t("list.partnerFilter"),
                    value: view.partner,
                    options: [{ value: "", label: t("list.allPartners") }, ...partners.map((x) => ({ value: x, label: x }))],
                    onChange: view.setPartner,
                  },
                ]}
                onReset={view.reset}
                canReset={filtered}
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
