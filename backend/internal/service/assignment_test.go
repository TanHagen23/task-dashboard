package service

import (
	"context"
	"testing"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type fakeAssignmentRepo []models.Assignment

func (f fakeAssignmentRepo) All(context.Context) ([]models.Assignment, error) { return f, nil }
func (f fakeAssignmentRepo) ByAssignee(context.Context, int) ([]models.Assignment, error) {
	return nil, nil
}

func TestAssignmentViews(t *testing.T) {
	// 21:00 UTC 16.12 — в Душанбе уже 17.12, поэтому срок 16.12 просрочен
	now := time.Date(2026, 12, 16, 21, 0, 0, 0, time.UTC)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	svc := NewAssignmentService(fakeAssignmentRepo{
		{ID: 1, Status: domain.StatusInProgress, GivenOn: day(1), DueOn: day(16)},
		{ID: 2, Status: domain.StatusInReview, GivenOn: day(1), DueOn: day(16)},
	}, clock.Fixed(now))

	got, err := svc.All(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !got[0].Overdue || got[0].Bucket != domain.BucketOverdue || got[0].DueOn != "2026-12-16" {
		t.Errorf("в работе с прошедшим сроком: %+v", got[0])
	}
	if !got[1].Overdue || got[1].Bucket != domain.BucketInReview {
		t.Errorf("на проверке с прошедшим сроком: %+v", got[1])
	}

	empty, err := svc.Mine(context.Background(), 7)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("пустой список должен быть [] (не nil): %#v, %v", empty, err)
	}
}
