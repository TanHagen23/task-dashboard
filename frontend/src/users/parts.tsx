import type { Role } from "../auth/roles";
import { t } from "../i18n";
import "./users.css";

/** «Иван Петров» → «ИП»: первые буквы первых двух слов. */
export function initialsOf(fullName: string): string {
  const words = fullName.trim().split(/\s+/).filter(Boolean);
  return words
    .slice(0, 2)
    .map((w) => [...w][0].toLocaleUpperCase("ru"))
    .join("");
}

/** Круглая аватарка с инициалами; имя рядом, поэтому скринридеру она не нужна. */
export function UserAvatar({ fullName }: { fullName: string }) {
  return (
    <span className="avatar user-avatar" aria-hidden="true">
      {initialsOf(fullName)}
    </span>
  );
}

/** Роль цветным бейджем (цвета — theme.css). */
export function RoleBadge({ role }: { role: Role }) {
  return <span className={`status role-${role}`}>{t(`users.roleName.${role}`)}</span>;
}

/** «Активен» или «Отключён». */
export function ActiveBadge({ active }: { active: boolean }) {
  return <span className={`status status-${active ? "active" : "disabled"}`}>{active ? t("users.active") : t("users.disabled")}</span>;
}
