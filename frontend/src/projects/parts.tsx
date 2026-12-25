import { t } from "../i18n";
import { Count } from "../shared/ui/Count";
import type { ProjectStatus } from "./types";
import "./projects.css";

/** Статус проекта цветным бейджем (цвета — в projects.css). */
export function ProjectStatusBadge({ status }: { status: ProjectStatus }) {
  return <span className={`status status-${status}`}>{t(`projectStatus.${status}`)}</span>;
}

/** Полоса исполнения проекта и процент: та же разметка, что у поручений. */
export function ProjectProgress({ value }: { value: number }) {
  return (
    <div className="progress">
      <progress max={100} value={value} aria-label={t("project.progress")} />
      <span>
        <Count value={value} />%
      </span>
    </div>
  );
}
