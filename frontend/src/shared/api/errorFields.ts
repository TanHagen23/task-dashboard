import { ApiError } from "./http";

// К какому полю формы относится ошибка сервера. Имя — то, что форма задала у поля (`Field name=…`).
// Несколько имён — разные формы называют поле по-своему: берётся первое, которое есть в открытом окне.
const FIELDS: Record<string, string[]> = {
  title_required: ["title"],
  title_too_long: ["title"],
  assignee_invalid: ["assignee"],
  given_by_invalid: ["givenBy"],
  bad_date: ["due", "startOn", "endOn"],
  due_in_past: ["due"],
  due_unchanged: ["due"],
  note_required: ["note"],
  note_too_long: ["note"],
  reason_required: ["reason"],
  reason_too_long: ["reason"],
  progress_invalid: ["progress"],
  progress_out_of_range: ["progress"],
  progress_unchanged: ["progress"],
  file_too_large: ["file"],
  file_type_not_allowed: ["file"],
  file_content_mismatch: ["file"],
  project_invalid: ["project"],
  project_same: ["project"],
  project_name_required: ["name"],
  project_name_too_long: ["name"],
  project_name_taken: ["name"],
  project_partner_required: ["partner"],
  project_partner_too_long: ["partner"],
  project_contract_required: ["contract"],
  project_contract_too_long: ["contract"],
  project_stage_required: ["stage"],
  project_stage_too_long: ["stage"],
  project_description_too_long: ["description"],
  project_department_invalid: ["department"],
  project_status_invalid: ["status"],
  project_progress_invalid: ["progress"],
  project_progress_out_of_range: ["progress"],
  project_dates_order: ["endOn"],
  user_name_required: ["fullName"],
  user_name_too_long: ["fullName"],
  user_login_required: ["login"],
  user_login_invalid: ["login"],
  user_login_taken: ["login"],
  user_password_too_short: ["password"],
  user_password_too_long: ["password"],
  user_role_invalid: ["role"],
  user_department_required: ["department"],
  user_department_invalid: ["department"],
  user_department_not_allowed: ["department"],
  user_department_taken: ["department"],
  // в окне «Изменить» отказ про роль стоит под полем «Роль»; в окне-подтверждении поля нет, и текст идёт абзацем
  user_self_role: ["role"],
  user_last_admin: ["role"],
  user_has_open_assignments: ["role"],
};

/** Имя поля, к которому относится ошибка, если такое поле есть в форме (`root`); иначе undefined. */
export function fieldOfError(err: unknown, root: ParentNode | null): string | undefined {
  if (!(err instanceof ApiError) || !root) return undefined;
  return FIELDS[err.code]?.find((name) => root.querySelector(`[data-field="${name}"]`));
}
