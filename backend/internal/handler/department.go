package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/middleware"
	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
)

type departmentService interface {
	List(ctx context.Context, actor models.User) ([]models.DepartmentStats, error)
}

// DepartmentHandler — GET /api/departments.
type DepartmentHandler struct{ svc departmentService }

func NewDepartmentHandler(svc departmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: svc}
}

type departmentList struct {
	Items []models.DepartmentStats `json:"items"`
}

func (h *DepartmentHandler) List(w http.ResponseWriter, r *http.Request) {
	withUser(w, r, func(u models.User) (any, error) {
		items, err := h.svc.List(r.Context(), u)
		return departmentList{items}, err
	})
}

// withUser — чтение для пользователя из сессии (не из запроса): чужие данные запросить нельзя.
func withUser(w http.ResponseWriter, r *http.Request, load func(models.User) (any, error)) {
	user, ok := middleware.UserFrom(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	out, err := load(user)
	if err != nil {
		fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, out)
}
