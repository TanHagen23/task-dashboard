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
	All(ctx context.Context, actor models.User) ([]models.AssignmentListItem, error)
	Mine(ctx context.Context, actor models.User) ([]models.AssignmentListItem, error)
	Archived(ctx context.Context, actor models.User) ([]models.AssignmentListItem, error)
	Detail(ctx context.Context, actor models.User, id int) (models.AssignmentDetail, error)
	Options(ctx context.Context, actor models.User) (models.AssignmentOptions, error)
	Create(ctx context.Context, actor models.User, in service.CreateInput) (int, error)
	Accept(ctx context.Context, actor models.User, id int) error
	SetProgress(ctx context.Context, actor models.User, id, progress int) error
	Submit(ctx context.Context, actor models.User, id int, in service.SubmitInput) error
	Approve(ctx context.Context, actor models.User, id int) error
	Return(ctx context.Context, actor models.User, id int, reason string) error
	Postpone(ctx context.Context, actor models.User, id int, dueOn, reason string) error
	SetProject(ctx context.Context, actor models.User, id int, projectID *int) error
	Archive(ctx context.Context, actor models.User, id int) error
	Unarchive(ctx context.Context, actor models.User, id int) error
	OpenFile(ctx context.Context, actor models.User, id, submissionID int) (service.File, error)
}

type AssignmentHandler struct {
	svc assignmentService
}

func NewAssignmentHandler(svc assignmentService) *AssignmentHandler {
	return &AssignmentHandler{svc: svc}
}

type assignmentList struct {
	Items []models.AssignmentListItem `json:"items"`
}

// list отдаёт список для пользователя из сессии, а не из запроса: чужой список запросить нельзя.
func (h *AssignmentHandler) list(load func(ctx context.Context, actor models.User) ([]models.AssignmentListItem, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := middleware.UserFrom(r.Context())
		if !ok {
			respond.Error(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		items, err := load(r.Context(), user)
		if err != nil {
			fail(w, r, err)
			return
		}
		respond.JSON(w, http.StatusOK, assignmentList{items})
	}
}

// All — все, кроме архивных; Mine — свои, кроме архивных; Archived — архив.
func (h *AssignmentHandler) All() http.HandlerFunc      { return h.list(h.svc.All) }
func (h *AssignmentHandler) Mine() http.HandlerFunc     { return h.list(h.svc.Mine) }
func (h *AssignmentHandler) Archived() http.HandlerFunc { return h.list(h.svc.Archived) }
