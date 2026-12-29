import { t } from "../i18n";
import { formatDate } from "../shared/format";
import { Count } from "../shared/ui/Count";
import type { Project, ProjectStatus } from "./types";
import "./projects.css";

/** «Начальник отдела · отдел»: ответственный за проект. Нет начальника — только отдел, нет отдела — пусто. */
export const responsibleOf = (p: Pick<Project, "head" | "department">): string =>
  [p.head, p.department].filter(Boolean).join(" · ");

/** Договор для карточки: «Договор: № Д-2026/014 до 31.03.2027». */
export const contractFull = (p: Pick<Project, "contract" | "contractUntil">): string =>
  p.contractUntil
    ? t("project.contractFull", { number: p.contract, date: formatDate(p.contractUntil) })
    : t("project.contractFullNoDate", { number: p.contract });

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
