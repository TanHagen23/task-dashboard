export type AssignmentStatus = "new" | "in_progress" | "in_review" | "done";

/** Значения фильтра «Статус» в списках; «overdue» считает сервер (срок прошёл, не исполнено). */
export const STATUS_FILTER_VALUES = ["new", "in_progress", "in_review", "done", "overdue"] as const;

/** Из чего выбирать в фильтрах списков (GET /api/assignments/filters). Исполнитель получает только своё. */
export interface ListFilters {
  assignees: { id: number; fullName: string; department?: string }[];
  departments: string[];
  projects: string[];
}
export type Bucket = AssignmentStatus | "overdue";

// Действия над поручением. Какие доступны, говорит сервер (поле allowed карточки и строки списка).
// Метка у даты срока; её нет у исполненных и у сроков дальше 3 дней (считает сервер, «сегодня» по Душанбе).
export interface Deadline {
  kind: "overdue" | "today" | "soon";
  days: number; // overdue — на сколько дней просрочено, soon — сколько осталось (1–3), today — 0
}

export type Command =
  | "accept"
  | "progress"
  | "submit"
  | "approve"
  | "return"
  | "postpone"
  | "archive"
  | "unarchive"
  | "project";

export interface Assignment {
  id: number;
  number: string;
  title: string;
  givenBy: string;
  assignee: string;
  department: string;
  givenOn: string; // ГГГГ-ММ-ДД
  dueOn: string;
  status: AssignmentStatus;
  bucket: Bucket; // сегмент и просрочку считает сервер
  overdue: boolean;
  deadline?: Deadline;
  progress: number;
  deadlineChanges: number; // сколько раз переносили срок
  evidence?: string; // начало текста сдачи, только у «на проверке»
  archivedAt?: string; // RFC 3339; есть только у поручений в архиве
  project?: string; // название проекта, если поручение к нему привязано
  projectId?: number;
}

// Строка списка: поручение и действия, доступные этому пользователю (по ним — иконки в строке).
export interface AssignmentListItem extends Assignment {
  allowed: Command[];
}

export interface Submission {
  id: number;
  note: string;
  fileName?: string;
  fileSize?: number;
  submittedBy: string;
  createdAt: string; // RFC 3339, время Душанбе
}

export interface HistoryEvent {
  id: number;
  action: string; // order_created, order_returned…
  actor: string;
  details: Record<string, unknown>; // {from,to,reason}, {reason}, {file}…
  at: string;
}

export interface AssignmentDetail extends Assignment {
  createdBy: string;
  acceptedAt?: string;
  submittedAt?: string;
  completedAt?: string;
  archivedBy?: string; // кто перенёс в архив
  submissions: Submission[];
  history: HistoryEvent[];
  allowed: Command[];
}

export interface Person {
  id: number;
  fullName: string;
  department?: string;
}

export interface AssignmentOptions {
  today: string; // ГГГГ-ММ-ДД
  executors: Person[];
  chiefs: Person[];
  projects: { id: number; name: string }[];
}
