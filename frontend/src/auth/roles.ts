import type { MessageKey } from "../i18n";
import type { IconName } from "../shared/ui/Icon";

export type Role = "chief" | "assistant" | "executor" | "admin";

export interface Section {
  path: string;
  label: MessageKey;
  /** Значок пункта меню (shared/ui/Icon). */
  icon: Extract<IconName, "dashboard" | "assignments" | "projects" | "departments" | "journal" | "my" | "users">;
  roles: readonly Role[];
}

// Единый список разделов: из него строятся меню, маршруты и их защита.
// Это удобство интерфейса; настоящая проверка роли — на сервере.
export const sections = {
  dashboard: { path: "/dashboard", label: "nav.dashboard", icon: "dashboard", roles: ["chief"] },
  assignments: { path: "/assignments", label: "nav.assignments", icon: "assignments", roles: ["chief", "assistant"] },
  projects: { path: "/projects", label: "nav.projects", icon: "projects", roles: ["chief", "assistant"] },
  departments: { path: "/departments", label: "nav.departments", icon: "departments", roles: ["chief", "assistant"] },
  journal: { path: "/journal", label: "nav.journal", icon: "journal", roles: ["chief", "assistant"] },
  myAssignments: { path: "/my", label: "nav.myAssignments", icon: "my", roles: ["executor"] },
  // администратор ведёт только учётные записи; к поручениям, проектам, дашборду и журналу доступа у него нет
  users: { path: "/users", label: "nav.users", icon: "users", roles: ["admin"] },
} as const satisfies Record<string, Section>;

export const sectionsFor = (role: Role): Section[] =>
  Object.values(sections).filter((s: Section) => s.roles.includes(role));

export const homePath = (role: Role): string => sectionsFor(role)[0].path;

export const canOpen = (role: Role, path: string): boolean => sectionsFor(role).some((s) => s.path === path);
