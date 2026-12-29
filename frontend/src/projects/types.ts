import type { AssignmentListItem, Deadline } from "../assignments/types";

export type ProjectStatus = "on_track" | "in_work" | "delayed" | "at_risk" | "completed";

/** Статусы в порядке формы и фильтра. */
export const PROJECT_STATUSES: readonly ProjectStatus[] = ["on_track", "in_work", "delayed", "at_risk", "completed"];

/** Действия над проектом; какие доступны, говорит сервер (поле allowed). */
export type ProjectCommand = "project_edit";

export interface Project {
  id: number;
  name: string;
  partner: string; // компания-партнёр
  contract: string; // номер договора
  contractUntil?: string; // срок договора, ГГГГ-ММ-ДД; необязателен
  stage: string;
  departmentId?: number; // нет у проектов, заведённых до карточки проекта
  department?: string;
  head?: string; // ответственный: начальник отдела проекта
  status: ProjectStatus;
  progress: number;
  startOn?: string; // ГГГГ-ММ-ДД
  endOn?: string;
  deadline?: Deadline; // метка у даты окончания; нет у завершённого проекта
  description: string;
  updatedAt: string; // «Последнее обновление»: последнее изменение проекта по журналу, RFC 3339, время Службы
  assignments: number; // поручений в проекте, архивные не считаются
  allowed: ProjectCommand[];
}

export interface ProjectChange {
  field: string; // name, partner, contract, contractUntil, stage, department, status, progress, startOn, endOn, description
  from?: string; // у описания значений нет
  to?: string;
}

export interface ProjectEvent {
  id: number;
  action: "project_created" | "project_updated";
  actor: string;
  details: { changes?: ProjectChange[] };
  at: string;
}

export interface ProjectDetail extends Project {
  createdAt: string;
  items: AssignmentListItem[]; // поручения проекта без архивных
  history: ProjectEvent[];
}

/** Тело создания и правки проекта (PUT и POST /api/projects). */
export interface ProjectInput {
  name: string;
  partner: string;
  contract: string;
  contractUntil: string; // пусто — срок не указан
  stage: string;
  departmentId: number;
  status: ProjectStatus;
  progress: number;
  startOn: string;
  endOn: string;
  description: string;
}

/** Блок «Проекты и компании» и карточка «Проекты» на дашборде (поле projects ответа GET /api/dashboard). */
export interface DashboardProjects {
  total: number;
  active: number; // проекты не в статусе «завершён»
  partners: number; // разных компаний-партнёров у активных проектов
  counts: Record<ProjectStatus, number>;
  /** Незавершённые проекты: ближайшая дата окончания первой, без даты в конце. */
  items: { id: number; name: string; partner: string; status: ProjectStatus; progress: number; endOn?: string; deadline?: Deadline }[];
}
