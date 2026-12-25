import { Link } from "react-router";
import { DueDate } from "../assignments/DueDate";
import { t } from "../i18n";
import { Count } from "../shared/ui/Count";
import { ProjectProgress, ProjectStatusBadge } from "../projects/parts";
import type { ProjectStatus } from "../projects/types";
import type { Dashboard } from "./types";

// Статусы, для которых на дашборде крупные цифры; остальные («в работе», «завершён») — одной строкой ниже.
const TILES: ProjectStatus[] = ["on_track", "delayed", "at_risk"];

// Блок «Проекты» начальника: сколько проектов по статусам и три ближайших по сроку окончания.
// Клик по цифре открывает «Проекты» с этим статусом, по проекту — его карточку.
export function ProjectsBlock({ projects }: { projects: Dashboard["projects"] }) {
  const { counts, nearest } = projects;
  const others = counts.in_work + counts.completed;
  return (
    <section className="card projects-block" aria-labelledby="projects-block-title">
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

      <h3 className="projects-block-subtitle">{t("dashboard.projects.nearest")}</h3>
      {nearest.length === 0 ? (
        <p className="muted">{t("dashboard.projects.nearestEmpty")}</p>
      ) : (
        <ul className="project-nearest" aria-label={t("dashboard.projects.tableLabel")}>
          {nearest.map((p) => (
            <li key={p.id}>
              <Link className="project-nearest-name" to={`/projects/${p.id}`}>
                {p.name}
              </Link>
              <ProjectStatusBadge status={p.status} />
              <ProjectProgress value={p.progress} />
              <DueDate a={{ dueOn: p.endOn, deadline: p.deadline }} layout="inline" />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
