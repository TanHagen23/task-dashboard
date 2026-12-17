package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/middleware"
	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
)

type assignmentService interface {
	All(ctx context.Context) ([]models.AssignmentView, error)
	Mine(ctx context.Context, userID int) ([]models.AssignmentView, error)
}

type AssignmentHandler struct {
	svc assignmentService
}

func NewAssignmentHandler(svc assignmentService) *AssignmentHandler {
	return &AssignmentHandler{svc: svc}
}

type assignmentList struct {
	Items []models.AssignmentView `json:"items"`
}

func (h *AssignmentHandler) All(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.All(r.Context())
	if err != nil {
		respond.Internal(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, assignmentList{items})
}

// Mine берёт исполнителя из сессии, а не из запроса: чужой список запросить нельзя.
func (h *AssignmentHandler) Mine(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFrom(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	items, err := h.svc.Mine(r.Context(), user.ID)
	if err != nil {
		respond.Internal(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, assignmentList{items})
}
