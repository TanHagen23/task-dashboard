import { t, tryT } from "../i18n";
import type { UserChange, UserEvent } from "./types";

// История учётной записи: строки для страницы пользователя и одна строка для журнала.
// Сервер пишет роль кодом, остальное как есть; текст собирается здесь. Пароля в записях нет.

const roleName = (code: string | undefined) => (code ? (tryT(`users.roleName.${code}`) ?? code) : "");

const value = (field: string, v: string | undefined) => {
  if (!v) return t("users.event.noValue");
  return field === "role" ? roleName(v) : v;
};

/** «Роль: Помощник → Начальник Службы». */
export function changeText(c: UserChange): string {
  const field = tryT(`users.fieldName.${c.field}`) ?? c.field;
  return t("users.event.change", { field, from: value(c.field, c.from), to: value(c.field, c.to) });
}

/** Подробности записи: у «создан» роль и отдел, у «изменён» — что стало. У остальных действий подробностей нет. */
export function eventLines(e: Pick<UserEvent, "action" | "details">): string[] {
  if (e.action === "user_created") {
    const lines = [];
    if (e.details.role) lines.push(t("users.event.createdRole", { role: roleName(e.details.role) }));
    if (e.details.department) lines.push(t("users.event.createdDepartment", { department: e.details.department }));
    return lines;
  }
  if (e.action === "user_updated") return (e.details.changes ?? []).map(changeText);
  return [];
}
