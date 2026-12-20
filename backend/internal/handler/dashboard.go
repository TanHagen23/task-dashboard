package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
)

type dashboardService interface {
	Get(ctx context.Context) (models.Dashboard, error)
}

type DashboardHandler struct {
	svc dashboardService
}

func NewDashboardHandler(svc dashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) Get(w http.ResponseWriter, r *http.Request) {
	dashboard, err := h.svc.Get(r.Context())
	if err != nil {
		respond.Internal(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, dashboard)
}
