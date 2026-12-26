import { Link } from "react-router";
import type { ReactNode } from "react";
import { t } from "../i18n";
import { ruPlural } from "../shared/format";
import { Count } from "../shared/ui/Count";
import type { Dashboard } from "./types";

// Карточка — ссылка на список с тем же отбором: число на карточке равно числу строк в списке,
// потому что обе стороны считают по одним непересекающимся группам (domain.BucketOf на сервере).
function StatCard({ id, to, label, tone, children }: { id: string; to: string; label: string; tone?: string; children: ReactNode }) {
  return (
    <Link className={tone ? `card stat stat-link ${tone}` : "card stat stat-link"} to={to} data-testid={`stat-${id}`}>
      <h2 className="stat-label">{label}</h2>
      <p className="stat-row">{children}</p>
    </Link>
  );
}

export function StatCards({ data }: { data: Dashboard }) {
  const { segments, inReviewOverdue, total, projects } = data;
  const partners = t(
    ruPlural(projects.partners, "dashboard.partnersOne", "dashboard.partnersFew", "dashboard.partnersMany") as
      | "dashboard.partnersOne"
      | "dashboard.partnersFew"
      | "dashboard.partnersMany",
    { n: projects.partners },
  );
  return (
    <section className="stats">
      <StatCard id="in_progress" to="/assignments?status=in_progress" label={t("status.in_progress")}>
        <span className="stat-value">
          <Count value={segments.in_progress} />
        </span>
        <span className="muted">{t("dashboard.inProgressNote")}</span>
      </StatCard>
      {/* ждёт решения начальника: при значении больше нуля подсвечена янтарным */}
      <StatCard id="in_review" to="/assignments?tab=review" label={t("status.in_review")} tone={segments.in_review > 0 ? "stat-review" : undefined}>
        <span className="stat-value">
          <Count value={segments.in_review} />
        </span>
        {inReviewOverdue > 0 ? (
          <span className="stat-alert">
            {t("dashboard.inReviewOverdue")} <Count value={inReviewOverdue} />
          </span>
        ) : (
          <span className="muted">{t("dashboard.inReviewNote")}</span>
        )}
      </StatCard>
      <StatCard id="overdue" to="/assignments?status=overdue" label={t("status.overdue")} tone={segments.overdue > 0 ? "stat-overdue" : undefined}>
        <span className="stat-value">
          <Count value={segments.overdue} />
        </span>
        <span className="muted">{t("dashboard.overdueNote")}</span>
      </StatCard>
      <StatCard id="done" to="/assignments?status=done" label={t("status.done")}>
        <span className="stat-value">
          <Count value={segments.done} />
        </span>
        <span className="muted">
          {t("dashboard.totalNote")} <Count value={total} />
        </span>
      </StatCard>
      <StatCard id="projects" to="/projects" label={t("dashboard.projectsCard")}>
        <span className="stat-value">
          <Count value={projects.active} />
        </span>
        <span className="muted">
          {t("dashboard.projectsCardNote")} · {partners}
        </span>
      </StatCard>
    </section>
  );
}
