package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/middleware"
	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
	"taskdashboard/internal/service"
)

type assignmentService interface {
	All(ctx context.Context) ([]models.AssignmentView, error)
	Mine(ctx context.Context, userID int) ([]models.AssignmentView, error)
	Detail(ctx context.Context, actor models.User, id int) (models.AssignmentDetail, error)
	Options(ctx context.Context, actor models.User) (models.AssignmentOptions, error)
	Create(ctx context.Context, actor models.User, in service.CreateInput) (int, error)
	Accept(ctx context.Context, actor models.User, id int) error
	SetProgress(ctx context.Context, actor models.User, id, progress int) error
	Submit(ctx context.Context, actor models.User, id int, in service.SubmitInput) error
	Approve(ctx context.Context, actor models.User, id int) error
	Return(ctx context.Context, actor models.User, id int, reason string) error
	Postpone(ctx context.Context, actor models.User, id int, dueOn, reason string) error
	OpenFile(ctx context.Context, actor models.User, id, submissionID int) (service.File, error)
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
