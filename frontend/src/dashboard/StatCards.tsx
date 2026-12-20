import { t } from "../i18n";
import { Count } from "../shared/ui/Count";
import type { Dashboard } from "./types";

export function StatCards({ data }: { data: Dashboard }) {
  const { segments, inReviewOverdue, total } = data;
  return (
    <section className="stats">
      <div className="card stat" data-testid="stat-in_progress">
        <h2 className="stat-label">{t("status.in_progress")}</h2>
        <p className="stat-row">
          <span className="stat-value">
            <Count value={segments.in_progress} />
          </span>
          <span className={segments.overdue > 0 ? "stat-alert" : "muted"}>
            <Count value={segments.overdue} /> {t("dashboard.overdueCount")}
          </span>
        </p>
      </div>
      <div className="card stat" data-testid="stat-in_review">
        <h2 className="stat-label">{t("status.in_review")}</h2>
        <p className="stat-row">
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
        </p>
      </div>
      <div className="card stat" data-testid="stat-done">
        <h2 className="stat-label">{t("status.done")}</h2>
        <p className="stat-row">
          <span className="stat-value">
            <Count value={segments.done} />
          </span>
          <span className="muted">
            {t("dashboard.totalNote")} <Count value={total} />
          </span>
        </p>
      </div>
    </section>
  );
}
