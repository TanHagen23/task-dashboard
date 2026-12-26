import type { Assignment, Bucket } from "../assignments/types";
import type { DashboardProjects } from "../projects/types";

/** Ответ GET /api/dashboard. Все цифры считает сервер. */
export interface Dashboard {
  updatedAt: string; // RFC 3339, время Душанбе
  total: number;
  segments: Record<Bucket, number>; // не пересекаются, сумма равна total
  // карточки «В работе», «На проверке», «Просрочено» и «Исполнено» берут числа из segments, как и кольцо
  inReviewOverdue: number; // «на проверке» с прошедшим сроком: в «Просрочено» не входят, пометка на карточке «На проверке»
  departments: { name: string; count: number }[];
  weeks: { from: string; to: string; count: number }[];
  items: Assignment[];
  projects: DashboardProjects;
}
