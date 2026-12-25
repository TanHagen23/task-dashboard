import type { Assignment, Bucket } from "../assignments/types";
import type { DashboardProjects } from "../projects/types";

/** Ответ GET /api/dashboard. Все цифры считает сервер. */
export interface Dashboard {
  updatedAt: string; // RFC 3339, время Душанбе
  total: number;
  segments: Record<Bucket, number>; // не пересекаются, сумма равна total
  inProgress: number; // карточка «В работе»: все в работе, включая просроченные; новые не входят
  inProgressOverdue: number; // из них просрочено
  inReviewOverdue: number;
  departments: { name: string; count: number }[];
  weeks: { from: string; to: string; count: number }[];
  items: Assignment[];
  projects: DashboardProjects;
}
