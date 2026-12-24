import { t } from "../i18n";
import { Icon } from "../shared/ui/Icon";
import type { Assignment } from "./types";

export function StatusBadge({ assignment }: { assignment: Assignment }) {
  const { bucket, overdue } = assignment;
  return (
    <span className="statuses">
      <span className={`status status-${bucket}`}>{t(`status.${bucket}`)}</span>
      {/* «На проверке» с прошедшим сроком показывает оба бейджа; второй — значком, чтобы строка не росла
          (число дней просрочки и так в метке у даты срока) */}
      {overdue && bucket !== "overdue" && (
        <span
          className="status status-overdue status-compact"
          role="img"
          aria-label={t("status.overdue")}
          title={t("status.overdue")}
        >
          <Icon name="alert" />
        </span>
      )}
    </span>
  );
}
