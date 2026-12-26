package service

import (
	"cmp"
	"context"
	"slices"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type dashboardRepo interface {
	All(ctx context.Context) ([]models.Assignment, error)
	Projects(ctx context.Context) ([]models.Project, error)
}

type DashboardService struct {
	repo  dashboardRepo
	clock clock.Clock
}

func NewDashboardService(repo dashboardRepo, clk clock.Clock) *DashboardService {
	return &DashboardService{repo: repo, clock: clk}
}

// Get считает дашборд. «Сейчас» берётся один раз, чтобы все цифры относились к одному дню.
func (s *DashboardService) Get(ctx context.Context) (models.Dashboard, error) {
	list, err := s.repo.All(ctx)
	if err != nil {
		return models.Dashboard{}, err
	}
	projects, err := s.repo.Projects(ctx)
	if err != nil {
		return models.Dashboard{}, err
	}
	now := s.clock.Now()
	today := clock.Today(clock.Fixed(now))

	d := models.Dashboard{
		UpdatedAt: now.In(clock.Location()).Format(time.RFC3339),
		Total:     len(list),
		Segments: map[domain.Bucket]int{
			domain.BucketNew: 0, domain.BucketInProgress: 0, domain.BucketInReview: 0,
			domain.BucketDone: 0, domain.BucketOverdue: 0,
		},
		Departments: []models.DepartmentCount{},
		Weeks:       make([]models.WeekCount, domain.DashboardWeeks),
		Items:       assignmentViews(list, today),
		Projects:    dashboardProjects(projects, today),
	}
	for i := range d.Weeks {
		from := clock.AddDays(today, 7*i)
		d.Weeks[i] = models.WeekCount{From: from.Format(time.DateOnly), To: clock.AddDays(from, 6).Format(time.DateOnly)}
	}

	byDepartment := map[string]int{}
	for _, v := range d.Items {
		d.Segments[v.Bucket]++
		if v.Status == domain.StatusInReview && v.Overdue {
			d.InReviewOverdue++
		}
		byDepartment[v.Department]++
	}
	for _, a := range list {
		if week, ok := domain.WeekIndex(a.DueOn, today); ok {
			d.Weeks[week].Count++
		}
	}
	for name, count := range byDepartment {
		d.Departments = append(d.Departments, models.DepartmentCount{Name: name, Count: count})
	}
	slices.SortFunc(d.Departments, func(a, b models.DepartmentCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Name, b.Name))
	})
	return d, nil
}

// dashboardProjectRows — сколько проектов показывает таблица дашборда («Все проекты» ведут в полный список).
const dashboardProjectRows = 8

// dashboardProjects считает блок «Проекты и компании»: проекты по статусам, число незавершённых и их компаний-партнёров
// и таблицу незавершённых проектов. Проекты без даты окончания (заведённые до даты в карточке) идут в конце таблицы.
func dashboardProjects(list []models.Project, today time.Time) models.DashboardProjects {
	out := models.DashboardProjects{Total: len(list), Counts: map[string]int{}, Items: []models.DashboardProject{}}
	for _, status := range domain.ProjectStatuses {
		out.Counts[status] = 0
	}
	var open []models.Project
	partners := map[string]bool{}
	for _, p := range list {
		out.Counts[p.Status]++
		if domain.ProjectActive(p.Status) {
			open = append(open, p)
			partners[normalizeText(p.Partner)] = true
		}
	}
	out.Active, out.Partners = len(open), len(partners)
	slices.SortFunc(open, func(a, b models.Project) int {
		if (a.EndOn == nil) != (b.EndOn == nil) {
			if a.EndOn == nil {
				return 1
			}
			return -1
		}
		if a.EndOn != nil {
			if c := a.EndOn.Compare(*b.EndOn); c != 0 {
				return c
			}
		}
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	for _, p := range open[:min(dashboardProjectRows, len(open))] {
		row := models.DashboardProject{ID: p.ID, Name: p.Name, Partner: p.Partner, Status: p.Status, Progress: p.Progress}
		if p.EndOn != nil {
			row.EndOn = p.EndOn.Format(time.DateOnly)
			row.Deadline = projectDeadline(p.Status, *p.EndOn, today)
		}
		out.Items = append(out.Items, row)
	}
	return out
}
