/** Строка страницы «Отделы». Ответ GET /api/departments; цифры считает сервер, архивные не входят. */
export interface DepartmentStats {
  id: number;
  name: string;
  head: string;
  inWork: number;
  inReview: number;
  overdue: number;
  done: number;
  total: number;
}
