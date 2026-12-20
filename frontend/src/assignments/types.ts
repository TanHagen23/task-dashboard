export type AssignmentStatus = "new" | "in_progress" | "in_review" | "done";
export type Bucket = AssignmentStatus | "overdue";

// Действия над поручением. Какие доступны, говорит сервер (поле allowed карточки).
export type Command = "accept" | "progress" | "submit" | "approve" | "return" | "postpone";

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
  progress: number;
  deadlineChanges: number; // сколько раз переносили срок
  evidence?: string; // начало текста сдачи, только у «на проверке»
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
}
