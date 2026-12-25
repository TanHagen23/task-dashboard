import { Link } from "react-router";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { formatDate } from "../shared/format";
import { Page } from "../shared/layout/Page";
import { Count } from "../shared/ui/Count";
import { DataTable, type Column } from "../shared/ui/DataTable";
import { Loaded } from "../shared/ui/Loaded";
import { EmptyState } from "../shared/ui/State";
import type { Project } from "./types";
import "./projects.css";

// Клик по проекту открывает «Поручения», отфильтрованные по нему (параметр project, см. useListParams).
const listPath = (p: Project) => (p.assignments > 0 ? `/assignments?project=${encodeURIComponent(p.name)}` : undefined);

const columns: Column<Project>[] = [
  {
    key: "name",
    header: t("project.name"),
    label: null,
    className: "col-title",
    cell: (p) =>
      p.assignments > 0 ? (
        <Link className="cell-title" to={listPath(p)!} title={t("project.openAssignments")}>
          {p.name}
        </Link>
      ) : (
        <span className="cell-title">{p.name}</span>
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
  { key: "stage", header: t("project.stage"), className: "col-stage", cell: (p) => p.stage },
  {
    key: "status",
    header: t("project.status"),
    className: "col-fit",
    cell: (p) => <span className={`status status-${p.status}`}>{t(`projectStatus.${p.status}`)}</span>,
  },
  {
    key: "progress",
    header: t("project.progress"),
    className: "col-progress",
    cell: (p) => (
      <div className="progress">
        <progress max={100} value={p.progress} aria-label={t("project.progress")} />
        <span>
          <Count value={p.progress} />%
        </span>
      </div>
    ),
  },
  {
    key: "assignments",
    header: t("project.assignments"),
    className: "col-count",
    cell: (p) =>
      p.assignments > 0 ? <Count value={p.assignments} /> : <span className="muted">{t("project.noAssignments")}</span>,
  },
  { key: "updatedAt", header: t("project.lastUpdate"), className: "col-fit", cell: (p) => formatDate(p.updatedAt.slice(0, 10)) },
];

// Проекты для начальника Службы и помощника: только чтение. Сначала те, где риск или задержка.
export function ProjectsPage() {
  const list = useApi<{ items: Project[] }>("/api/projects");
  return (
    <Page title={t("project.title")} subtitle={t("project.subtitle")}>
      <Loaded query={list}>
        {({ items }) => (
          <DataTable
            label={t("project.tableLabel")}
            rows={items}
            rowKey={(p) => p.id}
            rowHref={listPath}
            empty={<EmptyState inline title={t("emptyState.projects.title")} hint={t("emptyState.projects.hint")} />}
            columns={columns}
          />
        )}
      </Loaded>
    </Page>
  );
}
