package service

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type stubRepo struct {
	list     []models.Assignment
	projects []models.Project
	err      error
}

func (s stubRepo) All(context.Context) ([]models.Assignment, error) { return s.list, s.err }

func (s stubRepo) Projects(context.Context) ([]models.Project, error) { return s.projects, s.err }

func TestDashboard(t *testing.T) {
	// 20:00 UTC 16 декабря — в Душанбе уже 17 декабря
	now := clock.Fixed(time.Date(2026, 12, 16, 20, 0, 0, 0, time.UTC))
	due := func(day int) time.Time { return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC) }
	a := func(dept string, status domain.Status, dueOn time.Time) models.Assignment {
		return models.Assignment{Department: dept, Status: status, DueOn: dueOn}
	}
	repo := stubRepo{list: []models.Assignment{
		a("Б", domain.StatusInProgress, due(16)), // вчера → просрочено
		a("Б", domain.StatusNew, due(10)),        // просроченное новое → тоже «просрочено»
		a("Б", domain.StatusInReview, due(16)),   // на проверке с прошедшим сроком
		a("А", domain.StatusInProgress, due(17)), // сегодня: не просрочено, первая неделя
		a("А", domain.StatusNew, due(23)),        // последний день первой недели
		a("В", domain.StatusInReview, due(24)),   // вторая неделя
		a("В", domain.StatusDone, due(1)),
		a("В", domain.StatusDone, time.Date(2027, 1, 13, 0, 0, 0, 0, time.UTC)),       // последний день 4-й недели
		a("В", domain.StatusInProgress, time.Date(2027, 1, 14, 0, 0, 0, 0, time.UTC)), // уже дальше
	}}

	d, err := NewDashboardService(repo, now).Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	wantSegments := map[domain.Bucket]int{
		domain.BucketNew: 1, domain.BucketInProgress: 2, domain.BucketInReview: 2,
		domain.BucketDone: 2, domain.BucketOverdue: 2,
	}
	if d.Total != 9 || !reflect.DeepEqual(d.Segments, wantSegments) || d.InReviewOverdue != 1 {
		t.Errorf("total=%d segments=%v inReviewOverdue=%d", d.Total, d.Segments, d.InReviewOverdue)
	}
	// карточки и круг берут числа из одних и тех же групп: сумма групп равна всему числу поручений
	sum := 0
	for _, n := range d.Segments {
		sum += n
	}
	if sum != d.Total || sum != len(d.Items) {
		t.Errorf("сумма групп %d, всего %d, строк %d", sum, d.Total, len(d.Items))
	}
	wantDepartments := []models.DepartmentCount{{Name: "В", Count: 4}, {Name: "Б", Count: 3}, {Name: "А", Count: 2}}
	if !reflect.DeepEqual(d.Departments, wantDepartments) {
		t.Errorf("отделы: %v", d.Departments)
	}
	wantWeeks := []models.WeekCount{
		{From: "2026-12-17", To: "2026-12-23", Count: 2},
		{From: "2026-12-24", To: "2026-12-30", Count: 1},
		{From: "2026-12-31", To: "2027-01-06", Count: 0},
		{From: "2027-01-07", To: "2027-01-13", Count: 1},
	}
	if !reflect.DeepEqual(d.Weeks, wantWeeks) {
		t.Errorf("недели: %v", d.Weeks)
	}
	if d.UpdatedAt != "2026-12-17T01:00:00+05:00" {
		t.Errorf("updatedAt: %s", d.UpdatedAt)
	}
}

func TestDashboardEmptyAndError(t *testing.T) {
	now := clock.Fixed(time.Date(2026, 12, 17, 7, 0, 0, 0, time.UTC))

	d, err := NewDashboardService(stubRepo{}, now).Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	// фронт ждёт пустые списки, а не null
	if strings.Contains(string(raw), "null") || d.Total != 0 || len(d.Weeks) != 4 {
		t.Errorf("пустой дашборд: %s", raw)
	}

	boom := errors.New("boom")
	if _, err := NewDashboardService(stubRepo{err: boom}, now).Get(context.Background()); !errors.Is(err, boom) {
		t.Errorf("ошибка репозитория потерялась: %v", err)
	}
}
