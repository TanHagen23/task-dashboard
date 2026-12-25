package service

import (
	"context"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type projectRepo interface {
	Projects(ctx context.Context) ([]models.Project, error)
}

// ProjectService — страница «Проекты»: только чтение, начальник Службы и помощник.
type ProjectService struct {
	repo  projectRepo
	clock clock.Clock
}

func NewProjectService(repo projectRepo, clk clock.Clock) *ProjectService {
	return &ProjectService{repo: repo, clock: clk}
}

func (s *ProjectService) List(ctx context.Context, actor models.User) ([]models.ProjectView, error) {
	if actor.Role != domain.RoleChief && actor.Role != domain.RoleAssistant {
		return nil, models.ErrForbidden
	}
	list, err := s.repo.Projects(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models.ProjectView, len(list))
	for i, p := range list {
		out[i] = models.ProjectView{
			ID: p.ID, Name: p.Name, Partner: p.Partner, Contract: p.Contract, Stage: p.Stage,
			Status: p.Status, Progress: p.Progress, Assignments: p.Assignments,
			UpdatedAt: stamp(&p.UpdatedAt),
		}
	}
	return out, nil
}
