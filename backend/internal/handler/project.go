package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/models"
)

type projectService interface {
	List(ctx context.Context, actor models.User) ([]models.ProjectView, error)
}

// ProjectHandler — GET /api/projects.
type ProjectHandler struct{ svc projectService }

func NewProjectHandler(svc projectService) *ProjectHandler { return &ProjectHandler{svc: svc} }

type projectList struct {
	Items []models.ProjectView `json:"items"`
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	withUser(w, r, func(u models.User) (any, error) {
		items, err := h.svc.List(r.Context(), u)
		return projectList{items}, err
	})
}
