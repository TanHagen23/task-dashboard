import { api } from "../shared/api/http";
import type { ProjectInput } from "./types";

export const createProject = (body: ProjectInput) => api<{ id: number }>("/api/projects", { method: "POST", body });

export const updateProject = (id: number, body: ProjectInput) => api<void>(`/api/projects/${id}`, { method: "PUT", body });
