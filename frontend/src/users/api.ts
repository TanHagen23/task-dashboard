import { api } from "../shared/api/http";
import type { EditUserInput, NewUserInput } from "./types";

export const createUser = (body: NewUserInput) => api<{ id: number }>("/api/users", { method: "POST", body });

export const updateUser = (id: number, body: EditUserInput) => api<void>(`/api/users/${id}`, { method: "PUT", body });

export const resetUserPassword = (id: number, password: string) =>
  api<void>(`/api/users/${id}/password`, { method: "POST", body: { password } });

export const disableUser = (id: number) => api<void>(`/api/users/${id}/disable`, { method: "POST" });

export const enableUser = (id: number) => api<void>(`/api/users/${id}/enable`, { method: "POST" });
