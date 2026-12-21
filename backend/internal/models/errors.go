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
)

// Is позволяет errors.Is(err, models.ErrInvalidTransition) сравнивать по коду.
func (e *RuleError) Is(target error) bool {
	t, ok := target.(*RuleError)
	return ok && t.Code == e.Code
}
