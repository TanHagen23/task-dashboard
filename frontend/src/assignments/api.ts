import { api } from "../shared/api/http";

const base = (id: number) => `/api/assignments/${id}`;
const post = (url: string, body?: unknown) => api<void>(url, { method: "POST", body });

export interface NewAssignment {
  title: string;
  assigneeId: number;
  givenById: number;
  dueOn: string;
  projectId?: number | null; // необязательно: сразу привязать к проекту
}

export const createAssignment = (body: NewAssignment) =>
  api<{ id: number }>("/api/assignments", { method: "POST", body });

export const acceptAssignment = (id: number) => post(`${base(id)}/accept`);
export const setProgress = (id: number, progress: number) => post(`${base(id)}/progress`, { progress });
export const approveAssignment = (id: number) => post(`${base(id)}/approve`);
export const returnAssignment = (id: number, reason: string) => post(`${base(id)}/return`, { reason });
export const postponeAssignment = (id: number, dueOn: string, reason: string) =>
  post(`${base(id)}/postpone`, { dueOn, reason });
/** Сменить проект поручения; null снимает проект. */
export const setAssignmentProject = (id: number, projectId: number | null) => post(`${base(id)}/project`, { projectId });
export const archiveAssignment = (id: number) => post(`${base(id)}/archive`);
export const unarchiveAssignment = (id: number) => post(`${base(id)}/unarchive`);

export function submitAssignment(id: number, note: string, file: File | null) {
  const form = new FormData();
  form.set("note", note);
  if (file) form.set("file", file);
  return post(`${base(id)}/submit`, form);
}

// Файл скачивается обычной ссылкой: cookie с сессией браузер приложит сам.
export const fileUrl = (id: number, submissionId: number) => `${base(id)}/submissions/${submissionId}/file`;
