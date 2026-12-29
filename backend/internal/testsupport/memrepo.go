// Package testsupport — подставные хранилища для тестов: данные в памяти вместо PostgreSQL и диска.
// Подставная БД повторяет CHECK-ограничения настоящей схемы (migrations/*.sql),
// поэтому тест падает, если сервис пытается записать то, что настоящая БД отвергла бы.
package testsupport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/filestore"
	"taskdashboard/internal/models"
)

// Logged — запись журнала. Entity пуст у записей о поручении, "project" — у записей о проекте
// (номера поручений и проектов независимы, поэтому одного EntityID мало).
type Logged struct {
	EntityID int
	Entity   string
	models.NewEvent
}

type MemRepo struct {
	mu          sync.Mutex
	Items       map[int]models.Assignment
	Subs        map[int][]models.Submission
	Log         []Logged
	ExecutorsOf []models.Person
	ChiefsOf    []models.Person
	// EmptyDepartments — отделы без начальника (для страницы «Отделы»)
	EmptyDepartments []string
	// ProjectsList — проекты; число поручений берётся из Items (по названию проекта, без архивных)
	ProjectsList []models.Project
	// UserNameOf — имя пользователя по номеру для записей журнала о пользователях (его задаёт MemUsers)
	UserNameOf func(id int) string
	FailApply  error // если задано, Apply отказывает после решения сервиса (как сбой БД)
	nextID     int
	nextSub    int
}

func NewMemRepo() *MemRepo {
	return &MemRepo{Items: map[int]models.Assignment{}, Subs: map[int][]models.Submission{}, nextID: 100, nextSub: 1}
}

// Put кладёт поручение как есть (для заготовок теста).
func (m *MemRepo) Put(a models.Assignment) models.Assignment {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Items[a.ID] = a
	return a
}

// Events возвращает записи журнала поручения.
func (m *MemRepo) Events(id int) []Logged {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Logged
	for _, e := range m.Log {
		if e.EntityID == id && e.Entity == "" {
			out = append(out, e)
		}
	}
	return out
}

// ProjectEvents возвращает записи журнала проекта.
func (m *MemRepo) ProjectEvents(id int) []Logged {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Logged
	for _, e := range m.Log {
		if e.EntityID == id && e.Entity == "project" {
			out = append(out, e)
		}
	}
	return out
}

func (m *MemRepo) Actions(id int) []string {
	var out []string
	for _, e := range m.Events(id) {
		out = append(out, e.Action)
	}
	return out
}

func (m *MemRepo) withCounts(a models.Assignment) models.Assignment {
	a.DeadlineChanges = 0
	for _, e := range m.Log {
		if e.EntityID == a.ID && e.Entity == "" && e.Action == domain.ActionAssignmentDeadlineChanged {
			a.DeadlineChanges++
		}
	}
	a.Evidence = ""
	if subs := m.Subs[a.ID]; a.Status == domain.StatusInReview && len(subs) > 0 {
		a.Evidence = subs[len(subs)-1].Note
	}
	return a
}

// All — без архивных, как в настоящем репозитории.
func (m *MemRepo) All(context.Context) ([]models.Assignment, error) {
	return m.filter(func(a models.Assignment) bool { return a.ArchivedAt == nil }), nil
}

func (m *MemRepo) Archived(context.Context) ([]models.Assignment, error) {
	return m.filter(func(a models.Assignment) bool { return a.ArchivedAt != nil }), nil
}

func (m *MemRepo) filter(keep func(models.Assignment) bool) []models.Assignment {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.Assignment
	for _, a := range m.Items {
		if keep(a) {
			out = append(out, m.withCounts(a))
		}
	}
	sortByID(out)
	return out
}

func (m *MemRepo) ByAssignee(_ context.Context, userID int) ([]models.Assignment, error) {
	all, _ := m.All(context.Background())
	var out []models.Assignment
	for _, a := range all {
		if a.AssigneeID == userID {
			out = append(out, a)
		}
	}
	return out, nil
}

func sortByID(list []models.Assignment) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j].ID < list[j-1].ID; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

func (m *MemRepo) ByID(_ context.Context, id int) (models.Assignment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.Items[id]
	if !ok {
		return a, models.ErrNotFound
	}
	return m.withCounts(a), nil
}

func (m *MemRepo) Submissions(_ context.Context, id int) ([]models.Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]models.Submission(nil), m.Subs[id]...), nil
}

func (m *MemRepo) Submission(_ context.Context, id, submissionID int) (models.Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.Subs[id] {
		if s.ID == submissionID {
			return s, nil
		}
	}
	return models.Submission{}, models.ErrNotFound
}

func (m *MemRepo) History(_ context.Context, id int) ([]models.Event, error) {
	var out []models.Event
	for i, e := range m.Events(id) {
		out = append(out, models.Event{ID: i + 1, Action: e.Action, Actor: fmt.Sprintf("user-%d", e.ActorID), Details: e.Details, At: e.At})
	}
	return out, nil
}

func (m *MemRepo) Executors(context.Context) ([]models.Person, error) { return m.ExecutorsOf, nil }
func (m *MemRepo) Chiefs(context.Context) ([]models.Person, error)    { return m.ChiefsOf, nil }

func (m *MemRepo) Apply(_ context.Context, id int, decide func(models.Assignment) (models.Change, error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur, ok := m.Items[id]
	if !ok {
		return models.ErrNotFound
	}
	ch, err := decide(m.withCounts(cur))
	if err != nil {
		return err
	}
	if m.FailApply != nil {
		return m.FailApply
	}
	next := cur
	if ch.Status != nil {
		next.Status = *ch.Status
	}
	if ch.Progress != nil {
		next.Progress = *ch.Progress
	}
	if ch.DueOn != nil {
		next.DueOn = *ch.DueOn
	}
	if ch.AcceptedAt != nil {
		next.AcceptedAt = ch.AcceptedAt
	}
	if ch.SubmittedAt != nil {
		next.SubmittedAt = ch.SubmittedAt
	}
	if ch.CompletedAt != nil {
		next.CompletedAt = ch.CompletedAt
	}
	switch {
	case ch.Unarchive:
		next.ArchivedAt, next.ArchivedBy = nil, ""
	case ch.ArchivedAt != nil:
		next.ArchivedAt = ch.ArchivedAt
		if ch.ArchivedBy != nil {
			next.ArchivedBy = fmt.Sprintf("user-%d", *ch.ArchivedBy)
		}
	}
	if ch.SetProject {
		next.Project, next.ProjectID = m.projectLink(ch.ProjectID)
	}
	if err := checkConstraints(next); err != nil {
		return err
	}
	m.Items[id] = next
	if s := ch.Submission; s != nil {
		sub := models.Submission{ID: m.nextSub, Note: s.Note, SubmittedBy: fmt.Sprintf("user-%d", s.SubmittedBy), CreatedAt: s.At}
		if s.File != nil {
			sub.FileName, sub.FileKey, sub.FileSize = s.File.Name, s.File.Key, s.File.Size
		}
		m.nextSub++
		m.Subs[id] = append(m.Subs[id], sub)
	}
	for _, e := range ch.Events {
		m.Log = append(m.Log, Logged{EntityID: id, NewEvent: e})
	}
	return nil
}

func (m *MemRepo) Create(_ context.Context, year int, in models.NewAssignment) (models.CreatedAssignment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prefix := fmt.Sprintf("ПР-%d-", year)
	seq := 0
	for _, a := range m.Items {
		var n int
		if strings.HasPrefix(a.Number, prefix) {
			fmt.Sscanf(strings.TrimPrefix(a.Number, prefix), "%d", &n)
			seq = max(seq, n)
		}
	}
	m.nextID++
	a := models.Assignment{
		ID: m.nextID, Number: fmt.Sprintf("%s%03d", prefix, seq+1), Title: in.Title, AssigneeID: in.AssigneeID,
		GivenOn: in.GivenOn, DueOn: in.DueOn, Status: domain.StatusNew,
	}
	if in.DueOn.Before(in.GivenOn) {
		return models.CreatedAssignment{}, errors.New("CHECK: срок раньше даты поручения")
	}
	if in.ProjectID != nil {
		if a.Project, a.ProjectID = m.projectLink(in.ProjectID); a.ProjectID == 0 {
			return models.CreatedAssignment{}, errors.New("FK: нет такого проекта")
		}
	}
	m.Items[a.ID] = a
	for _, e := range in.Events {
		m.Log = append(m.Log, Logged{EntityID: a.ID, NewEvent: e})
	}
	return models.CreatedAssignment{ID: a.ID, Number: a.Number}, nil
}

// checkConstraints — те же CHECK, что в таблице orders.
func checkConstraints(a models.Assignment) error {
	switch {
	case a.Progress < 0 || a.Progress > 100:
		return errors.New("CHECK: progress вне 0..100")
	case (a.Status == domain.StatusDone) != (a.Progress == 100):
		return fmt.Errorf("CHECK: статус %s при прогрессе %d", a.Status, a.Progress)
	case a.Status == domain.StatusNew && a.Progress != 0:
		return errors.New("CHECK: новое поручение с прогрессом")
	case a.Status != domain.StatusNew && a.AcceptedAt == nil:
		return errors.New("CHECK: не новое, но нет accepted_at")
	case (a.Status == domain.StatusInReview || a.Status == domain.StatusDone) && a.SubmittedAt == nil:
		return errors.New("CHECK: на проверке или исполнено без submitted_at")
	case a.Status == domain.StatusDone && a.CompletedAt == nil:
		return errors.New("CHECK: исполнено без completed_at")
	case a.DueOn.Before(a.GivenOn):
		return errors.New("CHECK: срок раньше даты поручения")
	case (a.ArchivedAt == nil) != (a.ArchivedBy == ""):
		return errors.New("CHECK: archived_at без archived_by или наоборот")
	case a.ArchivedAt != nil && a.Status != domain.StatusDone:
		return errors.New("CHECK: в архиве не исполненное")
	}
	return nil
}

// MemFiles — файлы в памяти.
type MemFiles struct {
	mu    sync.Mutex
	Data  map[string][]byte
	count int
	// OpenErr — сбой чтения, не «файла нет» (нет доступа, диск): Open возвращает его для любого ключа
	OpenErr error
}

func NewMemFiles() *MemFiles { return &MemFiles{Data: map[string][]byte{}} }

func (f *MemFiles) Save(r io.Reader, max int64) (string, int64, error) {
	data, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return "", 0, err
	}
	if int64(len(data)) > max {
		return "", 0, filestore.ErrTooLarge
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.count++
	key := fmt.Sprintf("%032x", f.count)
	f.Data[key] = data
	return key, int64(len(data)), nil
}

func (f *MemFiles) Open(key string) (io.ReadCloser, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.OpenErr != nil {
		return nil, f.OpenErr
	}
	data, ok := f.Data[key]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return io.NopCloser(strings.NewReader(string(data))), nil
}

func (f *MemFiles) Delete(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Data, key)
}

func (f *MemFiles) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Data)
}

// Day — календарная дата 00:00 UTC, как отдаёт pgx для DATE.
func Day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// Departments — отделы из ExecutorsOf (у каждого исполнителя свой отдел) и EmptyDepartments без начальника.
func (m *MemRepo) Departments(context.Context) ([]models.Department, error) {
	var out []models.Department
	for i, p := range m.ExecutorsOf {
		out = append(out, models.Department{ID: i + 1, Name: p.Department, HeadID: p.ID, Head: p.FullName})
	}
	for i, name := range m.EmptyDepartments {
		out = append(out, models.Department{ID: 100 + i, Name: name})
	}
	return out, nil
}

// projectLink — название и номер проекта для связи с поручением; («», 0), если проекта нет (nil или чужой номер).
func (m *MemRepo) projectLink(id *int) (string, int) {
	if id == nil {
		return "", 0
	}
	for _, p := range m.ProjectsList {
		if p.ID == *id {
			return p.Name, p.ID
		}
	}
	return "", 0
}

// Projects — проекты с числом неархивных поручений, в порядке repository.Projects: риск, задержка, по плану, завершённые.
func (m *MemRepo) Projects(context.Context) ([]models.Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.projects(), nil
}

// withDepartment подставляет название отдела по номеру (как JOIN в настоящем запросе).
func (m *MemRepo) withDepartment(p models.Project) models.Project {
	deps, _ := m.Departments(context.Background())
	p.Department, p.Head = "", ""
	for _, d := range deps {
		if d.ID == p.DepartmentID {
			p.Department, p.Head = d.Name, d.Head
		}
	}
	return p
}

func (m *MemRepo) projects() []models.Project {
	out := slices.Clone(m.ProjectsList)
	for i := range out {
		out[i] = m.withDepartment(out[i])
		for _, a := range m.Items {
			if a.Project == out[i].Name && a.ArchivedAt == nil {
				out[i].Assignments++
			}
		}
	}
	rank := map[string]int{"at_risk": 0, "delayed": 1, "on_track": 2, "in_work": 2, "completed": 3}
	slices.SortStableFunc(out, func(a, b models.Project) int {
		if c := rank[a.Status] - rank[b.Status]; c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out
}

func (m *MemRepo) ProjectByID(_ context.Context, id int) (models.Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.projects() {
		if p.ID == id {
			return p, nil
		}
	}
	return models.Project{}, models.ErrNotFound
}

func (m *MemRepo) ProjectAssignments(_ context.Context, id int) ([]models.Assignment, error) {
	p, err := m.ProjectByID(context.Background(), id)
	if err != nil {
		return nil, err
	}
	return m.filter(func(a models.Assignment) bool { return a.Project == p.Name && a.ArchivedAt == nil }), nil
}

func (m *MemRepo) ProjectHistory(_ context.Context, id int) ([]models.Event, error) {
	var out []models.Event
	for i, e := range m.ProjectEvents(id) {
		out = append(out, models.Event{ID: i + 1, Action: e.Action, Actor: fmt.Sprintf("user-%d", e.ActorID), Details: e.Details, At: e.At})
	}
	return out, nil
}

// checkProject — те же CHECK и UNIQUE, что в таблице projects.
func (m *MemRepo) checkProject(id int, d models.ProjectData) error {
	switch {
	case !domain.ValidProjectStatus(d.Status):
		return errors.New("CHECK: статус проекта")
	case d.Progress < 0 || d.Progress > 100:
		return errors.New("CHECK: процент проекта вне 0..100")
	case d.EndOn.Before(d.StartOn):
		return errors.New("CHECK: окончание проекта раньше начала")
	case strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Partner) == "" ||
		strings.TrimSpace(d.Contract) == "" || strings.TrimSpace(d.Stage) == "":
		return errors.New("CHECK: пустое обязательное поле проекта")
	}
	for _, p := range m.ProjectsList {
		if p.ID != id && strings.EqualFold(strings.TrimSpace(p.Name), strings.TrimSpace(d.Name)) {
			return models.ErrProjectNameTaken
		}
	}
	return nil
}

func (m *MemRepo) CreateProject(_ context.Context, in models.NewProject) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.checkProject(0, in.ProjectData); err != nil {
		return 0, err
	}
	id := 1
	for _, p := range m.ProjectsList {
		id = max(id, p.ID+1)
	}
	m.ProjectsList = append(m.ProjectsList, applyProject(models.Project{ID: id, CreatedAt: in.At}, in.ProjectData, in.At))
	m.Log = append(m.Log, Logged{EntityID: id, Entity: "project", NewEvent: in.Event})
	return id, nil
}

func (m *MemRepo) UpdateProject(_ context.Context, id int, decide func(models.Project) (models.ProjectUpdate, error)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, p := range m.ProjectsList {
		if p.ID != id {
			continue
		}
		up, err := decide(m.withDepartment(p))
		if err != nil {
			return err
		}
		if m.FailApply != nil {
			return m.FailApply
		}
		if err := m.checkProject(id, up.ProjectData); err != nil {
			return err
		}
		m.ProjectsList[i] = applyProject(p, up.ProjectData, up.At)
		for _, e := range up.Events {
			m.Log = append(m.Log, Logged{EntityID: id, Entity: "project", NewEvent: e})
		}
		return nil
	}
	return models.ErrNotFound
}

// applyProject записывает поля формы в проект; название отдела подставляет Departments (по номеру).
func applyProject(p models.Project, d models.ProjectData, at time.Time) models.Project {
	start, end := d.StartOn, d.EndOn
	p.Name, p.Partner, p.Contract, p.Stage = d.Name, d.Partner, d.Contract, d.Stage
	p.ContractUntil = d.ContractUntil
	p.DepartmentID, p.Status, p.Progress, p.Description = d.DepartmentID, d.Status, d.Progress, d.Description
	p.StartOn, p.EndOn, p.UpdatedAt = &start, &end, at
	return p
}

// Activity и CountActivity повторяют отбор настоящего запроса (repository/activity.go) по журналу в памяти.
func (m *MemRepo) Activity(_ context.Context, f models.ActivityFilter) ([]models.ActivityRow, error) {
	rows := m.activity(f)
	if f.Offset >= len(rows) {
		return []models.ActivityRow{}, nil
	}
	return rows[f.Offset:min(len(rows), f.Offset+f.Limit)], nil
}

func (m *MemRepo) CountActivity(_ context.Context, f models.ActivityFilter) (int, error) {
	return len(m.activity(f)), nil
}

func (m *MemRepo) activity(f models.ActivityFilter) []models.ActivityRow {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.ActivityRow
	for i := len(m.Log) - 1; i >= 0; i-- { // новые сверху; при равном времени — позже добавленные
		e := m.Log[i]
		var a models.Assignment
		var pr models.Project
		userID, userName := 0, ""
		if e.Entity == "user" && m.UserNameOf != nil {
			userID, userName = e.EntityID, m.UserNameOf(e.EntityID)
		}
		if e.Entity == "project" {
			for _, p := range m.ProjectsList {
				if p.ID == e.EntityID {
					pr = p
				}
			}
		} else if e.Entity == "" {
			a = m.Items[e.EntityID]
		}
		actor := fmt.Sprintf("user-%d", e.ActorID)
		reason, _ := e.Details["reason"].(string)
		parts := []string{a.Number, a.Title, pr.Name, userName, actor, reason}
		if p, ok := e.Details["project"].(string); ok { // «создано в проекте…»
			parts = append(parts, p)
		}
		if e.Action == domain.ActionAssignmentProjectChanged { // «было → стало»: названия проектов
			from, _ := e.Details["from"].(string)
			to, _ := e.Details["to"].(string)
			parts = append(parts, from, to)
		}
		text := strings.ReplaceAll(strings.ToLower(strings.Join(parts, " ")), "ё", "е")
		switch {
		case f.Action != "" && e.Action != f.Action,
			f.AssigneeID != 0 && a.AssigneeID != f.AssigneeID,
			f.From != nil && e.At.Before(*f.From),
			f.Until != nil && !e.At.Before(*f.Until),
			f.Query != "" && !strings.Contains(text, f.Query):
			continue
		}
		out = append(out, models.ActivityRow{
			ID: int64(i + 1), At: e.At, Actor: actor, Action: e.Action, Details: e.Details,
			AssignmentID: a.ID, Number: a.Number, Title: a.Title, Archived: a.ArchivedAt != nil,
			ProjectID: pr.ID, ProjectName: pr.Name, UserID: userID, UserName: userName,
		})
	}
	// сортировка по времени (новые сверху); порядок добавления сохраняется при равном времени
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].At.After(out[j-1].At); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// AppendLog кладёт записи журнала о записи другого вида: entity — "user" (пользователь), "project" или "" (поручение).
func (m *MemRepo) AppendLog(entity string, id int, events ...models.NewEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range events {
		m.Log = append(m.Log, Logged{EntityID: id, Entity: entity, NewEvent: e})
	}
}

// OpenAssignmentsOf — сколько у пользователя поручений не в статусе «исполнено» (как считает БД).
func (m *MemRepo) OpenAssignmentsOf(userID int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, a := range m.Items {
		if a.AssigneeID == userID && a.Status != domain.StatusDone {
			n++
		}
	}
	return n
}

// LogOf возвращает записи журнала о записи вида entity.
func (m *MemRepo) LogOf(entity string, id int) []Logged {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Logged
	for _, e := range m.Log {
		if e.EntityID == id && e.Entity == entity {
			out = append(out, e)
		}
	}
	return out
}
