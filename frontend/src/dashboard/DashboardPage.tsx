import { AssignmentTable } from "../assignments/AssignmentTable";
import { t } from "../i18n";
import { formatTime } from "../shared/format";
import { Page } from "../shared/layout/Page";
import { DashboardGrid } from "./DashboardGrid";
import { DepartmentBars } from "./DepartmentBars";
import { StatCards } from "./StatCards";
import { StatusDonut } from "./StatusDonut";
import { useDashboard } from "./useDashboard";
import { WeekColumns } from "./WeekColumns";
import "./dashboard.css";

export function DashboardPage() {
  const { data, failed, retry } = useDashboard();
  const updated = data && formatTime(data.updatedAt);
  const subtitle = updated ? `${t("app.org")} · ${t("dashboard.updatedAt")} ${updated}` : t("app.org");

  return (
    <Page title={t("nav.dashboard")} subtitle={subtitle}>
      {!data && !failed && <p className="muted">{t("common.loading")}</p>}
      {!data && failed && (
        <div className="card state-card" role="alert">
          <p className="alert">{t("common.loadError")}</p>
          <button type="button" className="button" onClick={retry}>
            {t("common.retry")}
          </button>
        </div>
      )}
      {data && failed && (
        <p className="alert" role="alert">
          {t("dashboard.stale")} {updated}.
        </p>
      )}
      {data && data.total === 0 && <p className="card muted">{t("dashboard.empty")}</p>}
      {data && data.total > 0 && (
        <DashboardGrid>
          <StatCards data={data} />
          <section className="charts">
            <StatusDonut data={data} />
            <DepartmentBars departments={data.departments} />
            <WeekColumns weeks={data.weeks} />
          </section>
          <AssignmentTable
            items={data.items}
            showAssignee
            statusBesideProgress
            title={t("dashboard.assignmentsTable")}
            detailPath={(id) => `/assignments/${id}`}
          />
        </DashboardGrid>
      )}
    </Page>
  );
}
