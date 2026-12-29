package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type projectRepo interface {
	Projects(ctx context.Context) ([]models.Project, error)
	ProjectByID(ctx context.Context, id int) (models.Project, error)
	ProjectAssignments(ctx context.Context, id int) ([]models.Assignment, error) // без архивных
	ProjectHistory(ctx context.Context, id int) ([]models.Event, error)
	Departments(ctx context.Context) ([]models.Department, error)
	CreateProject(ctx context.Context, in models.NewProject) (int, error)
	UpdateProject(ctx context.Context, id int, decide func(models.Project) (models.ProjectUpdate, error)) error
}

// ProjectService — проекты: читают начальник Службы и помощник, заводит и правит только помощник.
type ProjectService struct {
	repo  projectRepo
	clock clock.Clock
}

func NewProjectService(repo projectRepo, clk clock.Clock) *ProjectService {
	return &ProjectService{repo: repo, clock: clk}
}

const (
	maxProjectNameRunes     = 150
	maxProjectPartnerRunes  = 150
	maxProjectContractRunes = 50
	maxProjectStageRunes    = 100
	maxProjectDescRunes     = 1000
)

func canReadProjects(actor models.User) bool {
	return actor.Role == domain.RoleChief || actor.Role == domain.RoleAssistant
}

// List — все проекты, сначала с риском и задержкой.
func (s *ProjectService) List(ctx context.Context, actor models.User) ([]models.ProjectView, error) {
	if !canReadProjects(actor) {
		return nil, models.ErrForbidden
	}
	list, err := s.repo.Projects(ctx)
	if err != nil {
		return nil, err
	}
	today := clock.Today(s.clock)
	out := make([]models.ProjectView, len(list))
	for i, p := range list {
		out[i] = projectView(p, today, actor)
	}
	return out, nil
}

// Detail — карточка: поля, связанные поручения и история изменений.
func (s *ProjectService) Detail(ctx context.Context, actor models.User, id int) (models.ProjectDetail, error) {
	if !canReadProjects(actor) {
		return models.ProjectDetail{}, models.ErrForbidden
	}
	p, err := s.repo.ProjectByID(ctx, id)
	if err != nil {
		return models.ProjectDetail{}, err
	}
	linked, err := s.repo.ProjectAssignments(ctx, id)
	if err != nil {
		return models.ProjectDetail{}, err
	}
	history, err := s.repo.ProjectHistory(ctx, id)
	if err != nil {
		return models.ProjectDetail{}, err
	}
	today := clock.Today(s.clock)
	d := models.ProjectDetail{
		ProjectView: projectView(p, today, actor),
		CreatedAt:   stampTime(p.CreatedAt),
		Items:       make([]models.AssignmentListItem, 0, len(linked)),
		History:     make([]models.EventView, 0, len(history)),
	}
	d.Assignments = len(linked) // число в карточке равно строкам таблицы
	for _, a := range linked {
		d.Items = append(d.Items, models.AssignmentListItem{AssignmentView: viewOf(a, today), Allowed: allowed(actor, a)})
	}
	for _, e := range history {
		if e.Details == nil {
			e.Details = map[string]any{}
		}
		d.History = append(d.History, models.EventView{ID: e.ID, Action: e.Action, Actor: e.Actor, Details: e.Details, At: stampTime(e.At)})
	}
	return d, nil
}

func projectView(p models.Project, today time.Time, actor models.User) models.ProjectView {
	v := models.ProjectView{
		ID: p.ID, Name: p.Name, Partner: p.Partner, Contract: p.Contract, Stage: p.Stage,
		DepartmentID: p.DepartmentID, Department: p.Department, Head: p.Head,
		Status: p.Status, Progress: p.Progress, Description: p.Description,
		UpdatedAt: stampTime(p.UpdatedAt), Assignments: p.Assignments,
		Allowed: []domain.Command{}, // в JSON пустой список, а не null
	}
	if p.ContractUntil != nil {
		v.ContractUntil = p.ContractUntil.Format(time.DateOnly)
	}
	if p.StartOn != nil {
		v.StartOn = p.StartOn.Format(time.DateOnly)
	}
	if p.EndOn != nil {
		v.EndOn = p.EndOn.Format(time.DateOnly)
		v.Deadline = projectDeadline(p.Status, *p.EndOn, today)
	}
	if domain.RoleMay(domain.CommandProjectEdit, actor.Role) {
		v.Allowed = append(v.Allowed, domain.CommandProjectEdit)
	}
	return v
}

// projectDeadline — метка у даты окончания по тем же правилам, что у срока поручения; у завершённого проекта её нет.
func projectDeadline(status string, end, today time.Time) *domain.Deadline {
	if !domain.ProjectActive(status) {
		return nil
	}
	d, ok := domain.DeadlineOf(domain.StatusInProgress, end, today)
	if !ok {
		return nil
	}
	return &d
}

// ProjectInput — поля формы проекта как их прислал клиент.
type ProjectInput struct {
	Name          string
	Partner       string
	Contract      string
	ContractUntil string // ГГГГ-ММ-ДД; пусто — срок договора не указан
	Stage         string
	DepartmentID  int
	Status        string
	Progress      int
	StartOn       string // ГГГГ-ММ-ДД
	EndOn         string
	Description   string
}

// Create заводит проект. Только помощник.
func (s *ProjectService) Create(ctx context.Context, actor models.User, in ProjectInput) (int, error) {
	if !domain.RoleMay(domain.CommandProjectCreate, actor.Role) {
		return 0, models.ErrForbidden
	}
	data, err := s.validate(ctx, in)
	if err != nil {
		return 0, err
	}
	now := s.clock.Now()
	return s.repo.CreateProject(ctx, models.NewProject{
		ProjectData: data, At: now,
		Event: models.NewEvent{Action: domain.ActionProjectCreated, ActorID: actor.ID, At: now},
	})
}

// Update меняет проект целиком. Только помощник. Что именно изменилось, остаётся в истории проекта.
func (s *ProjectService) Update(ctx context.Context, actor models.User, id int, in ProjectInput) error {
	if !domain.RoleMay(domain.CommandProjectEdit, actor.Role) {
		return models.ErrForbidden
	}
	data, err := s.validate(ctx, in)
	if err != nil {
		return err
	}
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.UpdateProject(ctx, id, func(cur models.Project) (models.ProjectUpdate, error) {
		changes := projectChanges(cur, data, departmentName(departments, data.DepartmentID))
		if len(changes) == 0 {
			return models.ProjectUpdate{}, models.ErrProjectNoChanges
		}
		return models.ProjectUpdate{
			ProjectData: data, At: now,
			Events: []models.NewEvent{{
				Action: domain.ActionProjectUpdated, ActorID: actor.ID, At: now, Details: map[string]any{"changes": changes},
			}},
		}, nil
	})
}

// validate проверяет поля и возвращает их очищенными. Те же правила в окне на фронте, но решает сервер.
func (s *ProjectService) validate(ctx context.Context, in ProjectInput) (models.ProjectData, error) {
	var d models.ProjectData
	var err error
	if d.Name, err = required(in.Name, maxProjectNameRunes, models.ErrProjectNameRequired, models.ErrProjectNameTooLong); err != nil {
		return d, err
	}
	if d.Partner, err = required(in.Partner, maxProjectPartnerRunes, models.ErrProjectPartnerRequired, models.ErrProjectPartnerTooLong); err != nil {
		return d, err
	}
	if d.Contract, err = required(in.Contract, maxProjectContractRunes, models.ErrProjectContractRequired, models.ErrProjectContractTooLong); err != nil {
		return d, err
	}
	if until := strings.TrimSpace(in.ContractUntil); until != "" {
		day, err := parseDay(until)
		if err != nil {
			return d, err
		}
		d.ContractUntil = &day
	}
	if d.Stage, err = required(in.Stage, maxProjectStageRunes, models.ErrProjectStageRequired, models.ErrProjectStageTooLong); err != nil {
		return d, err
	}
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return d, err
	}
	if departmentName(departments, in.DepartmentID) == "" {
		return d, models.ErrProjectDepartment
	}
	d.DepartmentID = in.DepartmentID
	if !domain.ValidProjectStatus(in.Status) {
		return d, models.ErrProjectStatus
	}
	d.Status = in.Status
	if !domain.ValidProjectProgress(in.Progress) {
		return d, models.ErrProjectProgressRange
	}
	d.Progress = in.Progress
	if d.StartOn, err = parseDay(in.StartOn); err != nil {
		return d, err
	}
	if d.EndOn, err = parseDay(in.EndOn); err != nil {
		return d, err
	}
	if d.EndOn.Before(d.StartOn) {
		return d, models.ErrProjectDatesOrder
	}
	desc := strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(desc) > maxProjectDescRunes {
		return d, models.ErrProjectDescTooLong
	}
	d.Description = desc
	return d, nil
}

func departmentName(list []models.Department, id int) string {
	for _, d := range list {
		if d.ID == id {
			return d.Name
		}
	}
	return ""
}

// projectChange — одна изменённая строка истории проекта. У описания значения не пишутся: текст длинный.
type projectChange struct {
	Field string `json:"field"`
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
}

// projectChanges сравнивает проект с новыми полями и перечисляет, что изменилось, в порядке формы.
func projectChanges(cur models.Project, next models.ProjectData, nextDepartment string) []projectChange {
	day := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.Format(time.DateOnly)
	}
	var out []projectChange
	add := func(field, from, to string) {
		if from != to {
			out = append(out, projectChange{Field: field, From: from, To: to})
		}
	}
	add("name", cur.Name, next.Name)
	add("partner", cur.Partner, next.Partner)
	add("contract", cur.Contract, next.Contract)
	add("contractUntil", day(cur.ContractUntil), day(next.ContractUntil))
	add("stage", cur.Stage, next.Stage)
	add("department", cur.Department, nextDepartment)
	add("status", cur.Status, next.Status)
	add("progress", strconv.Itoa(cur.Progress), strconv.Itoa(next.Progress))
	add("startOn", day(cur.StartOn), next.StartOn.Format(time.DateOnly))
	add("endOn", day(cur.EndOn), next.EndOn.Format(time.DateOnly))
	if cur.Description != next.Description {
		out = append(out, projectChange{Field: "description"})
	}
	return out
}

// projectChoices — проекты для выпадающего списка в окне поручения, по названию.
func projectChoices(list []models.Project) []models.ProjectChoice {
	out := make([]models.ProjectChoice, 0, len(list))
	for _, p := range list {
		out = append(out, models.ProjectChoice{ID: p.ID, Name: p.Name})
	}
	slices.SortFunc(out, func(a, b models.ProjectChoice) int { return strings.Compare(a.Name, b.Name) })
	return out
}
