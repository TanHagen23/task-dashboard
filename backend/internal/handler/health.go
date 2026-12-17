package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
)

type healthService interface {
	Check(ctx context.Context) models.Health
}

type HealthHandler struct {
	svc healthService
}

func NewHealthHandler(svc healthService) *HealthHandler {
	return &HealthHandler{svc: svc}
}

// Get отвечает 200, если сервер и БД в порядке, и 503 в остальных случаях.
func (h *HealthHandler) Get(w http.ResponseWriter, r *http.Request) {
	health := h.svc.Check(r.Context())
	code := http.StatusOK
	if health.Status != models.HealthOK {
		code = http.StatusServiceUnavailable
	}
	respond.JSON(w, code, health)
}
