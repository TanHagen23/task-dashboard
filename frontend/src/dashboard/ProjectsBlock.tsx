import { Link } from "react-router";
import { t } from "../i18n";
import { Count } from "../shared/ui/Count";
import { DataTable, type Column } from "../shared/ui/DataTable";
import { EmptyState } from "../shared/ui/State";
import { ProjectProgress, ProjectStatusBadge } from "../projects/parts";
import type { ProjectStatus } from "../projects/types";
import type { Dashboard } from "./types";

type Row = Dashboard["projects"]["items"][number];

// Статусы, для которых на дашборде крупные цифры; остальные («в работе», «завершён») — одной строкой ниже.
const TILES: ProjectStatus[] = ["on_track", "delayed", "at_risk"];

const columns: Column<Row>[] = [
  {
    key: "name",
    header: t("project.shortName"),
    label: null,
    className: "col-title",
    cell: (p) => (
      <Link className="cell-title" to={`/projects/${p.id}`}>
        {p.name}
      </Link>
    ),
  },
  { key: "partner", header: t("dashboard.projects.company"), className: "col-partner", cell: (p) => p.partner },
  { key: "status", header: t("project.status"), className: "col-fit", cell: (p) => <ProjectStatusBadge status={p.status} /> },
  { key: "progress", header: t("project.progress"), className: "col-progress", cell: (p) => <ProjectProgress value={p.progress} /> },
];

// Блок «Проекты и компании» начальника: плитки по статусам и таблица незавершённых проектов (проект, компания,
// статус цветом, прогресс; ближайший срок окончания первым). Клик по плитке открывает «Проекты» с этим статусом,
// по строке — карточку проекта.
export function ProjectsBlock({ projects }: { projects: Dashboard["projects"] }) {
  const { counts, items } = projects;
  const others = counts.in_work + counts.completed;
  return (
    <section className="projects-block" aria-labelledby="projects-block-title">
      <div className="card projects-summary">
        <div className="projects-block-head">
          <h2 id="projects-block-title">{t("dashboard.projects.title")}</h2>
          <Link to="/projects">{t("dashboard.projects.all")}</Link>
        </div>

        <ul className="project-tiles" aria-label={t("dashboard.projects.byStatus")}>
          {TILES.map((status) => (
            <li key={status}>
              <Link className={`project-tile status-${status}`} to={`/projects?status=${status}`} data-testid={`project-count-${status}`}>
                <span className="project-tile-label">{t(`projectStatus.${status}`)}</span>
                <span className="project-tile-value">
                  <Count value={counts[status]} />
                </span>
              </Link>
            </li>
          ))}
        </ul>
        {others > 0 && (
          <p className="muted projects-block-note">
            {t("dashboard.projects.others", { inWork: counts.in_work, completed: counts.completed })}
          </p>
        )}
      </div>

      <DataTable
        label={t("dashboard.projects.tableLabel")}
        rows={items}
        rowKey={(p) => p.id}
        rowHref={(p) => `/projects/${p.id}`}
        empty={<EmptyState inline title={t("dashboard.projects.empty")} />}
        columns={columns}
      />
    </section>
  );
}
