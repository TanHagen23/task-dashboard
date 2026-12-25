import { t } from "../i18n";
import { formatDate } from "../shared/format";
import type { Assignment, Deadline } from "./types";

/** Дата и метка срока: у поручения это срок, у проекта дата окончания (поля те же по смыслу). */
export type Due = Pick<Assignment, "dueOn" | "deadline">;

/** Текст метки: «Просрочено 5 дн.», «Сегодня», «Осталось 2 дн.». */
export function deadlineText(d: Deadline): string {
  return d.kind === "today" ? t("deadline.today") : t(`deadline.${d.kind}`, { n: d.days });
}

/** Метка срока цветом статуса: просрочено — как «Просрочено», сегодня и скоро — как «На проверке». */
export function DeadlineTag({ deadline }: { deadline?: Deadline }) {
  if (!deadline) return null;
  return <span className={`due-tag due-tag-${deadline.kind}`}>{deadlineText(deadline)}</span>;
}

/**
 * Дата срока и метка при ней. Саму дату не красим: просрочку показывают метка «Просрочено N дн.» и бейдж статуса.
 * Метку решает сервер (deadline): у исполненных и далёких сроков её нет,
 * тогда это просто дата. stack — метка мелкой строкой под датой (таблицы), inline — в той же строке.
 * note — «срок менялся (N раз)»: в таблицах под датой, в карточке после неё.
 */
export function DueDate({ a, layout = "stack", note }: { a: Due; layout?: "stack" | "inline"; note?: string | null }) {
  const date = <span>{formatDate(a.dueOn)}</span>;
  if (layout === "inline") {
    return (
      <span className="due-inline">
        {date}
        <DeadlineTag deadline={a.deadline} />
        {note && <small className="deadline-note">{note}</small>}
      </span>
    );
  }
  return (
    <span className="cell-stack">
      {date}
      <DeadlineTag deadline={a.deadline} />
      {note && <small className="deadline-note">{note}</small>}
    </span>
  );
}
