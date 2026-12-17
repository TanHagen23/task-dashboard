import { api } from "../shared/api/http";
import type { Role } from "./roles";

export interface User {
  id: number;
  login: string;
  fullName: string;
  role: Role;
  department?: string;
}

export const fetchMe = () => api<User>("/api/auth/me");

export const fetchAuthOptions = () => api<{ devLogin: boolean }>("/api/auth/options");

export const postLogin = (login: string, password: string) =>
  api<User>("/api/auth/login", { method: "POST", body: { login, password } });

export const postDevLogin = (role: Role) => api<User>("/api/auth/dev-login", { method: "POST", body: { role } });

export const postLogout = () => api<void>("/api/auth/logout", { method: "POST" });
