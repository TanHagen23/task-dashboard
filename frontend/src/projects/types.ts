export type ProjectStatus = "on_track" | "delayed" | "at_risk";

export interface Project {
  id: number;
  name: string;
  partner: string; // компания-партнёр
  contract: string; // номер договора
  stage: string;
  status: ProjectStatus;
  progress: number;
  updatedAt: string; // RFC 3339, время Службы
  assignments: number; // поручений в проекте, архивные не считаются
}
