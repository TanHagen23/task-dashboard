package handler

import (
	"context"
	"net/http"
	"strconv"

	"taskdashboard/internal/middleware"
	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
	"taskdashboard/internal/service"
)

type assignmentService interface {
	All(ctx context.Context, actor models.User, q service.ListQuery) ([]models.AssignmentListItem, error)
	Mine(ctx context.Context, actor models.User, q service.ListQuery) ([]models.AssignmentListItem, error)
	Archived(ctx context.Context, actor models.User, q service.ListQuery) ([]models.AssignmentListItem, error)
	Filters(ctx context.Context, actor models.User) (models.ListFilters, error)
	Detail(ctx context.Context, actor models.User, id int) (models.AssignmentDetail, error)
	Options(ctx context.Context, actor models.User) (models.AssignmentOptions, error)
	Create(ctx context.Context, actor models.User, in service.CreateInput) (models.CreatedAssignment, error)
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

// listQuery читает фильтр из адреса: ?q=&status=&assignee=&dept=&project=&from=&to=.
// Число в assignee, не являющееся положительным, — отказ bad_filter.
func listQuery(r *http.Request) (service.ListQuery, error) {
	v := r.URL.Query()
	q := service.ListQuery{
		Query: v.Get("q"), Status: v.Get("status"), Department: v.Get("dept"), Project: v.Get("project"),
		From: v.Get("from"), To: v.Get("to"),
	}
	if s := v.Get("assignee"); s != "" {
		id, err := strconv.Atoi(s)
		if err != nil || id <= 0 {
			return q, models.ErrBadFilter
		}
		q.AssigneeID = id
	}
	return q, nil
}

// list отдаёт список для пользователя из сессии, а не из запроса: чужой список запросить нельзя.
// Условия из адреса только сужают этот список.
func (h *AssignmentHandler) list(load func(ctx context.Context, actor models.User, q service.ListQuery) ([]models.AssignmentListItem, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := middleware.UserFrom(r.Context())
		if !ok {
			respond.Error(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		q, err := listQuery(r)
		if err != nil {
			fail(w, r, err)
			return
		}
		items, err := load(r.Context(), user, q)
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

// Filters — GET /api/assignments/filters: из чего выбирать в фильтрах (для роли из сессии).
func (h *AssignmentHandler) Filters(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFrom(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	out, err := h.svc.Filters(r.Context(), user)
	if err != nil {
		fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, out)
}
