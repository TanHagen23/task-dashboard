import type { CSSProperties } from "react";
import type { Bucket } from "../assignments/types";
import { t } from "../i18n";
import { Count } from "../shared/ui/Count";
import type { Dashboard } from "./types";

// Порядок по ходу работы. Он же разводит похожие цвета по разные стороны кольца.
const ORDER: readonly Bucket[] = ["new", "in_progress", "in_review", "done", "overdue"];

const RADIUS = 64;
const LENGTH = 2 * Math.PI * RADIUS;
const GAP = 2; // просвет между секторами

export function StatusDonut({ data }: { data: Dashboard }) {
  const { segments, total } = data;
  const filled = ORDER.filter((bucket) => segments[bucket] > 0).length;
  let start = 0;

  return (
    <div className="card chart-card">
      <h2>{t("dashboard.assignmentsByStatus")}</h2>
      <div className="donut">
        <svg viewBox="0 0 160 160" role="img" aria-label={`${t("dashboard.assignmentsByStatus")}: ${total}`}>
          {/* все пять секторов всегда на месте (пустые — нулевой длины), чтобы изменения шли плавно */}
          {ORDER.map((bucket) => {
            const share = (segments[bucket] / total) * LENGTH;
            const visible = share > 0 ? Math.max(share - (filled > 1 ? GAP : 0), 1) : 0;
            const from = start;
            start += share;
            return (
              <circle
                key={bucket}
                className={`donut-segment fill-${bucket}`}
                cx="80"
                cy="80"
                r={RADIUS}
                style={
                  {
                    strokeDasharray: `${visible} ${LENGTH - visible}`,
                    strokeDashoffset: -from,
                    // доли круга: по ним CSS рисует секторы один за другим
                    "--start": from / LENGTH,
                    "--share": share / LENGTH,
                  } as CSSProperties
                }
                transform="rotate(-90 80 80)"
              >
                <title>{`${t(`status.${bucket}`)}: ${segments[bucket]}`}</title>
              </circle>
            );
          })}
          {/* HTML внутри SVG: CSS-счётчик не работает в <text> */}
          <foreignObject x="30" y="49" width="100" height="42">
            <div className="donut-total">
              <Count value={total} />
            </div>
          </foreignObject>
          <text x="80" y="102" className="donut-caption">
            {t("dashboard.donutCaption")}
          </text>
        </svg>
        <ul className="legend">
          {ORDER.map((bucket) => (
            <li key={bucket} data-testid={`legend-${bucket}`}>
              <span className={`swatch fill-${bucket}`} />
              <span>{t(`status.${bucket}`)}</span>
              <strong>
                <Count value={segments[bucket]} />
              </strong>
            </li>
          ))}
        </ul>
      </div>
      <p className="muted chart-note">{t("dashboard.groupsNote")}</p>
    </div>
  );
}
