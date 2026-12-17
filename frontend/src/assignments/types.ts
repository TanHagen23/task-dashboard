export type AssignmentStatus = "new" | "in_progress" | "in_review" | "done";
export type Bucket = AssignmentStatus | "overdue";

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
}
