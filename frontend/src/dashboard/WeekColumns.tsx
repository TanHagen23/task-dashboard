import { t } from "../i18n";
import { formatDateRange } from "../shared/format";
import { Count } from "../shared/ui/Count";
import type { Dashboard } from "./types";

export function WeekColumns({ weeks }: { weeks: Dashboard["weeks"] }) {
  const max = Math.max(...weeks.map((w) => w.count), 1);
  const empty = weeks.every((w) => w.count === 0);
  return (
    <div className="card chart-card">
      <div>
        <h2>{t("dashboard.weeksTitle")}</h2>
        <p className="muted chart-note">{t("dashboard.weeksNote")}</p>
      </div>
      {empty ? (
        <p className="muted">{t("dashboard.weeksEmpty")}</p>
      ) : (
        <ul className="columns">
          {weeks.map((w, index) => {
            const range = formatDateRange(w.from, w.to);
            return (
              <li key={index} title={`${range}: ${w.count}`}>
                <span className="column-plot">
                  <strong>
                    <Count value={w.count} />
                  </strong>
                  {/* 24px сверху оставлены под число */}
                  <span className="column-fill" style={{ height: `calc((100% - 24px) * ${w.count / max})` }} />
                </span>
                <span className="column-label">{range}</span>
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
