import type { Role } from "../auth/roles";

/** Роли в порядке окна и фильтра. */
export const USER_ROLES: readonly Role[] = ["chief", "assistant", "executor", "admin"];

/** Действия над учётной записью; какие доступны, говорит сервер (поле allowed). */
export type UserCommand = "user_create" | "user_edit" | "user_reset_password" | "user_disable" | "user_enable";

export interface UserRow {
  id: number;
  login: string;
  fullName: string;
  role: Role;
  departmentId?: number; // только у начальника отдела
  department?: string;
  createdAt: string; // RFC 3339, время Службы
  active: boolean;
  disabledAt?: string;
  allowed: UserCommand[];
}

export interface DepartmentName {
  id: number;
  name: string;
}

/** Ответ GET /api/users: пароля и его хеша в нём нет. */
export interface UserList {
  items: UserRow[];
  departments: DepartmentName[];
  allowed: UserCommand[];
}

export interface UserChange {
  field: string; // fullName, role, department
  from?: string; // роль — кодом, остальное как есть
  to?: string;
}

export interface UserEvent {
  id: number;
  action: "user_created" | "user_updated" | "user_password_reset" | "user_disabled" | "user_enabled";
  actor: string;
  details: { login?: string; role?: string; department?: string; changes?: UserChange[] };
  at: string;
}

export interface UserDetail extends UserRow {
  history: UserEvent[];
  departments: DepartmentName[];
}

export interface NewUserInput {
  fullName: string;
  login: string;
  password: string;
  role: Role;
  departmentId: number; // 0 — без отдела
}

export interface EditUserInput {
  fullName: string;
  role: Role;
  departmentId: number;
}
