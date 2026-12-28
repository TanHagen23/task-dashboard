package handler

import (
	"errors"
	"net/http"

	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
)

// fail превращает ошибку сервиса в ответ. Отказы по правилам получают код, по которому
// фронт показывает понятный текст; всё остальное — 500 без подробностей.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var rule *models.RuleError
	switch {
	case errors.Is(err, models.ErrNotFound):
		respond.Error(w, http.StatusNotFound, "not_found")
	case errors.As(err, &rule):
		respond.Error(w, ruleStatus(rule.Code), rule.Code)
	default:
		respond.Internal(w, r, err)
	}
}

func ruleStatus(code string) int {
	switch code {
	case models.ErrForbidden.Code:
		return http.StatusForbidden
	case models.ErrInvalidTransition.Code, models.ErrAcceptFirst.Code,
		models.ErrArchived.Code, models.ErrArchiveNotDone.Code, models.ErrNotArchived.Code:
		return http.StatusConflict
	case models.ErrProjectNameTaken.Code,
		models.ErrUserLoginTaken.Code, models.ErrUserDepartmentTaken.Code, models.ErrUserSelfDisable.Code,
		models.ErrUserSelfRole.Code, models.ErrUserLastAdmin.Code, models.ErrUserOpenAssignments.Code,
		models.ErrUserAlreadyDisabled.Code, models.ErrUserAlreadyActive.Code:
		return http.StatusConflict
	case models.ErrFileTooLarge.Code:
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusUnprocessableEntity
}
