import type { Person } from "../assignments/types";

/** Строка журнала: событие и поручение, к которому оно относится. Ответ GET /api/activity. */
export interface JournalEntry {
  id: number;
  at: string; // RFC 3339, время Душанбе
  actor: string;
  actorRole: "chief" | "assistant" | "executor" | "admin";
  action: string; // order_created, order_returned…
  details: Record<string, unknown>; // {from,to,reason}, {reason}, {file}, {implicit}
  assignmentId?: number;
  number?: string;
  title?: string;
  archived?: boolean;
  projectId?: number; // запись о проекте (создан, изменён)
  project?: string;
  userId?: number; // запись о пользователе (создан, изменён, пароль сброшен, отключён, включён): без ссылки, страница пользователя начальнику и помощнику недоступна
  user?: string;
}

export interface JournalPage {
  items: JournalEntry[];
  total: number;
  page: number;
  pageSize: number;
  actions: string[];
  executors: Person[];
}
