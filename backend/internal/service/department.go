package service

import (
	"context"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type departmentRepo interface {
	Departments(ctx context.Context) ([]models.Department, error)
	All(ctx context.Context) ([]models.Assignment, error) // без архивных
}

// DepartmentService — страница «Отделы»: загрузка каждого отдела (начальник Службы и помощник).
type DepartmentService struct {
	repo  departmentRepo
	clock clock.Clock
}

func NewDepartmentService(repo departmentRepo, clk clock.Clock) *DepartmentService {
	return &DepartmentService{repo: repo, clock: clk}
}

// List считает поручения отделов по сегментам дашборда (domain.BucketOf), поэтому цифры
// совпадают с дашбордом. Поручение относится к отделу своего исполнителя; архивные не считаются.
func (s *DepartmentService) List(ctx context.Context, actor models.User) ([]models.DepartmentStats, error) {
	if actor.Role != domain.RoleChief && actor.Role != domain.RoleAssistant {
		return nil, models.ErrForbidden
	}
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.All(ctx)
	if err != nil {
		return nil, err
	}
	today := clock.Today(s.clock)
	out := make([]models.DepartmentStats, len(departments))
	byHead := map[int]*models.DepartmentStats{}
	for i, d := range departments {
		out[i] = models.DepartmentStats{ID: d.ID, Name: d.Name, Head: d.Head}
		if d.HeadID != 0 {
			byHead[d.HeadID] = &out[i]
		}
	}
	for _, a := range list {
		st := byHead[a.AssigneeID]
		if st == nil {
			continue
		}
		st.Total++
		switch domain.BucketOf(a.Status, a.DueOn, today) {
		case domain.BucketNew, domain.BucketInProgress:
			st.InWork++
		case domain.BucketInReview:
			st.InReview++
		case domain.BucketOverdue:
			st.Overdue++
		case domain.BucketDone:
			st.Done++
		}
	}
	return out, nil
}
