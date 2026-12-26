import { t } from "../i18n";
import { Count } from "../shared/ui/Count";
import type { Project, ProjectStatus } from "./types";
import "./projects.css";

/** «Начальник отдела · отдел»: ответственный за проект. Нет начальника — только отдел, нет отдела — пусто. */
export const responsibleOf = (p: Pick<Project, "head" | "department">): string =>
  [p.head, p.department].filter(Boolean).join(" · ");

/** Статус проекта цветным бейджем (цвета — в projects.css). */
export function ProjectStatusBadge({ status }: { status: ProjectStatus }) {
  return <span className={`status status-${status}`}>{t(`projectStatus.${status}`)}</span>;
}

/** Полоса исполнения проекта и процент: та же разметка, что у поручений. */
export function ProjectProgress({ value }: { value: number }) {
  return (
    <div className="progress">
      <progress max={100} value={value} aria-label={t("project.progress")} role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={value} />
      <span>
        <Count value={value} />%
      </span>
    </div>
  );
}
