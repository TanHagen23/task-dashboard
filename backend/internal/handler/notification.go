package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/models"
)

type notificationService interface {
	For(ctx context.Context, actor models.User) (models.Notifications, error)
}

// NotificationHandler — GET /api/notifications: колокольчик в шапке, для любой роли.
type NotificationHandler struct{ svc notificationService }

func NewNotificationHandler(svc notificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

func (h *NotificationHandler) Get(w http.ResponseWriter, r *http.Request) {
	withUser(w, r, func(u models.User) (any, error) { return h.svc.For(r.Context(), u) })
}
