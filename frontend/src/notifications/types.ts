import type { Deadline } from "../assignments/types";

export type NotificationKind = "in_review" | "overdue" | "due_soon" | "new" | "returned";

/** Строка колокольчика: поручение и причина, по которой о нём напоминают. */
export interface Notification {
  kind: NotificationKind;
  id: number; // поручение
  number: string;
  title: string;
  department: string;
  dueOn: string; // ГГГГ-ММ-ДД
  deadline?: Deadline;
  reason?: string; // причина возврата на доработку
}

/** Ответ GET /api/notifications: что требует внимания этой роли. count — число на значке. */
export interface Notifications {
  count: number;
  items: Notification[];
}
