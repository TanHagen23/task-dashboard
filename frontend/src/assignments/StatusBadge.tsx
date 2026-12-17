import { t } from "../i18n";
import type { Assignment } from "./types";

export function StatusBadge({ assignment }: { assignment: Assignment }) {
  const { bucket, overdue } = assignment;
  return (
    <span className="statuses">
      <span className={`status status-${bucket}`}>{t(`status.${bucket}`)}</span>
      {/* «На проверке» с прошедшим сроком показывает обе метки */}
      {overdue && bucket !== "overdue" && <span className="status status-overdue">{t("status.overdue")}</span>}
    </span>
  );
}
