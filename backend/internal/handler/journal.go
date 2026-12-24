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

type journalService interface {
	Page(ctx context.Context, actor models.User, q service.JournalQuery) (models.ActivityPage, error)
}

type JournalHandler struct {
	svc journalService
}

func NewJournalHandler(svc journalService) *JournalHandler {
	return &JournalHandler{svc: svc}
}

// Get — GET /api/activity?action=&executor=&from=&to=&q=&page=
func (h *JournalHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFrom(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	v := r.URL.Query()
	q := service.JournalQuery{Action: v.Get("action"), From: v.Get("from"), To: v.Get("to"), Query: v.Get("q")}
	var err error
	if s := v.Get("executor"); s != "" {
		if q.AssigneeID, err = strconv.Atoi(s); err != nil || q.AssigneeID <= 0 {
			fail(w, r, models.ErrBadFilter)
			return
		}
	}
	if s := v.Get("page"); s != "" {
		if q.Page, err = strconv.Atoi(s); err != nil || q.Page <= 0 {
			fail(w, r, models.ErrBadFilter)
			return
		}
	}
	page, err := h.svc.Page(r.Context(), user, q)
	if err != nil {
		fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, page)
}
