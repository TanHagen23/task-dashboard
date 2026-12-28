package models

import "errors"

var (
	ErrNotFound           = errors.New("не найдено")
	ErrInvalidCredentials = errors.New("неверный логин или пароль")
	ErrUnauthenticated    = errors.New("нет действующей сессии")
	// ErrAccountDisabled — пароль верный, но учётную запись отключил администратор.
	// Сообщается только после верного пароля: так логин нельзя перебирать, выясняя, что он существует.
	ErrAccountDisabled = errors.New("учётная запись отключена")
)

// RuleError — отказ по правилам предметной области. Код уходит на фронт,
// где по нему подбирается понятный текст из словаря; HTTP-статус выбирает handler.
type RuleError struct{ Code string }

func (e *RuleError) Error() string { return e.Code }

func rule(code string) *RuleError { return &RuleError{Code: code} }

// Отказы. Сравнивать через errors.Is (код сопоставляется ниже) или errors.As.
var (
	ErrForbidden         = rule("forbidden")          // роль не та
	ErrInvalidTransition = rule("invalid_transition") // действие недоступно в текущем статусе
	ErrAcceptFirst       = rule("accept_first")       // прогресс до «Принято»
	ErrArchived          = rule("archived")           // поручение в архиве: сначала вернуть
	ErrArchiveNotDone    = rule("archive_not_done")   // в архив только исполненное
	ErrNotArchived       = rule("not_archived")       // вернуть из архива то, что не в архиве

	ErrTitleRequired     = rule("title_required")
	ErrTitleTooLong      = rule("title_too_long")
	ErrNoteRequired      = rule("note_required")
	ErrNoteTooLong       = rule("note_too_long")
	ErrReasonRequired    = rule("reason_required")
	ErrReasonTooLong     = rule("reason_too_long")
	ErrProgressInvalid   = rule("progress_invalid") // нет числа, null, строка или дробь: не считать это нулём
	ErrProgressRange     = rule("progress_out_of_range")
	ErrProgressUnchanged = rule("progress_unchanged")
	ErrBadDate           = rule("bad_date")
	ErrDueInPast         = rule("due_in_past")
	ErrDueUnchanged      = rule("due_unchanged")
	ErrAssigneeInvalid   = rule("assignee_invalid")
	ErrGivenByInvalid    = rule("given_by_invalid")
	ErrFileTooLarge      = rule("file_too_large")
	ErrFileType          = rule("file_type_not_allowed")
	ErrFileContent       = rule("file_content_mismatch") // первые байты не совпадают с расширением
	ErrBadFilter         = rule("bad_filter")            // неверный фильтр: неизвестное действие, исполнитель или статус, «с» позже «по»

	// Проекты и привязка поручения к проекту
	ErrProjectInvalid          = rule("project_invalid") // нет такого проекта (привязка поручения)
	ErrProjectSame             = rule("project_same")    // у поручения уже этот проект (или его и не было)
	ErrProjectNameRequired     = rule("project_name_required")
	ErrProjectNameTooLong      = rule("project_name_too_long")
	ErrProjectNameTaken        = rule("project_name_taken") // название уникально
	ErrProjectPartnerRequired  = rule("project_partner_required")
	ErrProjectPartnerTooLong   = rule("project_partner_too_long")
	ErrProjectContractRequired = rule("project_contract_required")
	ErrProjectContractTooLong  = rule("project_contract_too_long")
	ErrProjectStageRequired    = rule("project_stage_required")
	ErrProjectStageTooLong     = rule("project_stage_too_long")
	ErrProjectDescTooLong      = rule("project_description_too_long")
	ErrProjectDepartment       = rule("project_department_invalid")
	ErrProjectStatus           = rule("project_status_invalid")
	ErrProjectProgressInvalid  = rule("project_progress_invalid") // нет числа, null, строка или дробь
	ErrProjectProgressRange    = rule("project_progress_out_of_range")
	ErrProjectDatesOrder       = rule("project_dates_order") // окончание раньше начала
	ErrProjectNoChanges        = rule("project_no_changes")

	// Пользователи (админ-панель)
	ErrUserNameRequired      = rule("user_name_required")
	ErrUserNameTooLong       = rule("user_name_too_long")
	ErrUserLoginRequired     = rule("user_login_required")
	ErrUserLoginInvalid      = rule("user_login_invalid") // не латиница, цифры и «_», или не 3–32 знака
	ErrUserLoginTaken        = rule("user_login_taken")   // логин уникален без учёта регистра
	ErrUserPasswordShort     = rule("user_password_too_short")
	ErrUserPasswordLong      = rule("user_password_too_long")
	ErrUserRoleInvalid       = rule("user_role_invalid")
	ErrUserDepartmentNeeded  = rule("user_department_required")    // у начальника отдела отдел обязателен
	ErrUserDepartmentInvalid = rule("user_department_invalid")     // нет такого отдела
	ErrUserDepartmentNotUsed = rule("user_department_not_allowed") // отдел только у начальника отдела
	ErrUserDepartmentTaken   = rule("user_department_taken")       // в отделе один начальник
	ErrUserNoChanges         = rule("user_no_changes")
	ErrUserSelfDisable       = rule("user_self_disable") // нельзя отключить самого себя
	ErrUserSelfRole          = rule("user_self_role")    // нельзя сменить себе роль
	ErrUserLastAdmin         = rule("user_last_admin")   // последнего активного администратора не отключить и не лишить роли
	ErrUserOpenAssignments   = rule("user_has_open_assignments")
	ErrUserAlreadyDisabled   = rule("user_already_disabled")
	ErrUserAlreadyActive     = rule("user_already_active")
)

// Is позволяет errors.Is(err, models.ErrInvalidTransition) сравнивать по коду.
func (e *RuleError) Is(target error) bool {
	t, ok := target.(*RuleError)
	return ok && t.Code == e.Code
}
