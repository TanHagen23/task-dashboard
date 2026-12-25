import { t, tryT, type MessageKey } from "../i18n";
import { formatDate } from "../shared/format";
import type { ProjectChange } from "./types";

// Что изменилось в проекте: одна строка истории и короткий список для журнала.
// Сервер пишет поля как есть (statuses и даты кодами и ГГГГ-ММ-ДД, процент числом строкой); текст собирается здесь.

const FIELD_LABELS: Record<string, MessageKey> = {
  name: "project.name",
  partner: "project.partner",
  contract: "project.contract",
  stage: "project.stage",
  department: "project.department",
  status: "project.status",
  progress: "project.progress",
  startOn: "project.startOn",
  endOn: "project.endOn",
  description: "project.description",
};

export const fieldLabel = (field: string): string => {
  const key = FIELD_LABELS[field];
  return key ? t(key) : field;
};

function valueText(field: string, value: string | undefined): string {
  if (!value) return t("project.noValue");
  switch (field) {
    case "status":
      return tryT(`projectStatus.${value}`) ?? value;
    case "progress":
      return `${value}%`;
    case "startOn":
    case "endOn":
      return formatDate(value);
  }
  return value;
}

/** «Статус: По плану → Задержка». У описания значений нет: «Описание изменено». */
export function describeChange(c: ProjectChange): string {
  if (c.field === "description") return t("project.event.descriptionChanged");
  return t("project.event.change", { field: fieldLabel(c.field), from: valueText(c.field, c.from), to: valueText(c.field, c.to) });
}

/** «название проекта, статус, исполнение» — для журнала, где подробности одной строкой. */
export function changedFields(changes: ProjectChange[]): string {
  return changes.map((c) => fieldLabel(c.field).toLocaleLowerCase("ru")).join(", ");
}
