package models

import "errors"

var (
	ErrNotFound           = errors.New("не найдено")
	ErrInvalidCredentials = errors.New("неверный логин или пароль")
	ErrUnauthenticated    = errors.New("нет действующей сессии")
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
)

// Is позволяет errors.Is(err, models.ErrInvalidTransition) сравнивать по коду.
func (e *RuleError) Is(target error) bool {
	t, ok := target.(*RuleError)
	return ok && t.Code == e.Code
}
