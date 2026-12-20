package service

import (
	"context"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type assignmentRepo interface {
	All(ctx context.Context) ([]models.Assignment, error)
	ByAssignee(ctx context.Context, userID int) ([]models.Assignment, error)
}

type AssignmentService struct {
	repo  assignmentRepo
	clock clock.Clock
}

func NewAssignmentService(repo assignmentRepo, clk clock.Clock) *AssignmentService {
	return &AssignmentService{repo: repo, clock: clk}
}

// All — все поручения (начальник Службы и помощник).
func (s *AssignmentService) All(ctx context.Context) ([]models.AssignmentView, error) {
	list, err := s.repo.All(ctx)
	if err != nil {
		return nil, err
	}
	return s.views(list), nil
}

// Mine — только поручения этого исполнителя.
func (s *AssignmentService) Mine(ctx context.Context, userID int) ([]models.AssignmentView, error) {
	list, err := s.repo.ByAssignee(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.views(list), nil
}

func (s *AssignmentService) views(list []models.Assignment) []models.AssignmentView {
	return assignmentViews(list, clock.Today(s.clock))
}

func assignmentViews(list []models.Assignment, today time.Time) []models.AssignmentView {
	out := make([]models.AssignmentView, 0, len(list)) // в JSON пустой список это [], а не null
	for _, a := range list {
		out = append(out, models.AssignmentView{
			ID:         a.ID,
			Number:     a.Number,
			Title:      a.Title,
			GivenBy:    a.GivenBy,
			Assignee:   a.Assignee,
			Department: a.Department,
			GivenOn:    a.GivenOn.Format("2006-01-02"),
			DueOn:      a.DueOn.Format("2006-01-02"),
			Status:     a.Status,
			Bucket:     domain.BucketOf(a.Status, a.DueOn, today),
			Overdue:    domain.IsOverdue(a.Status, a.DueOn, today),
			Progress:   a.Progress,
		})
	}
	return out
}
