import { t } from "../i18n";
import { Count } from "../shared/ui/Count";
import type { Dashboard } from "./types";

export function DepartmentBars({ departments }: { departments: Dashboard["departments"] }) {
  const max = Math.max(...departments.map((d) => d.count), 1);
  // Порядок в разметке постоянный, а на экране места задаёт CSS order:
  // переставленный узел терял бы плавный переход.
  const stable = [...departments].sort((a, b) => a.name.localeCompare(b.name));
  return (
    <div className="card chart-card">
      <h2>{t("dashboard.assignmentsByDepartment")}</h2>
      <ul className="bars">
        {stable.map((d) => {
          const name = d.name || t("dashboard.noDepartment");
          return (
            <li key={d.name} title={`${name}: ${d.count}`} style={{ order: departments.indexOf(d) }}>
              <span className="bar-name">{name}</span>
              <span className="bar-track">
                <span className="bar-fill" style={{ width: `${(d.count / max) * 100}%` }} />
              </span>
              <strong>
                <Count value={d.count} />
              </strong>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
