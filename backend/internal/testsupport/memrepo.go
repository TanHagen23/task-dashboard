// Package testsupport — подставные хранилища для тестов: данные в памяти вместо PostgreSQL и диска.
// Подставная БД повторяет CHECK-ограничения настоящей схемы (migrations/0001_init.sql),
// поэтому тест падает, если сервис пытается записать то, что настоящая БД отвергла бы.
package testsupport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/filestore"
	"taskdashboard/internal/models"
)

type Logged struct {
	EntityID int
	models.NewEvent
}

type MemRepo struct {
	mu          sync.Mutex
	Items       map[int]models.Assignment
	Subs        map[int][]models.Submission
	Log         []Logged
	ExecutorsOf []models.Person
	ChiefsOf    []models.Person
	FailApply   error // если задано, Apply отказывает после решения сервиса (как сбой БД)
	nextID      int
	nextSub     int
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
		if e.EntityID == id {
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
		if e.EntityID == a.ID && e.Action == domain.ActionAssignmentDeadlineChanged {
			a.DeadlineChanges++
		}
	}
	a.Evidence = ""
	if subs := m.Subs[a.ID]; a.Status == domain.StatusInReview && len(subs) > 0 {
		a.Evidence = subs[len(subs)-1].Note
	}
	return a
}

func (m *MemRepo) All(context.Context) ([]models.Assignment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.Assignment
	for _, a := range m.Items {
		out = append(out, m.withCounts(a))
	}
	sortByID(out)
	return out, nil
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

func (m *MemRepo) Create(_ context.Context, year int, in models.NewAssignment) (int, error) {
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
		return 0, errors.New("CHECK: срок раньше даты поручения")
	}
	m.Items[a.ID] = a
	for _, e := range in.Events {
		m.Log = append(m.Log, Logged{EntityID: a.ID, NewEvent: e})
	}
	return a.ID, nil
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
	}
	return nil
}

// MemFiles — файлы в памяти.
type MemFiles struct {
	mu    sync.Mutex
	Data  map[string][]byte
	count int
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
	data, ok := f.Data[key]
	if !ok {
		return nil, errors.New("нет файла")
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
