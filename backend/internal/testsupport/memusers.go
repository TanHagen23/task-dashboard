package testsupport

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type memUser struct {
	models.UserRecord
	Hash string
}

// MemUsers — пользователи в памяти вместо таблицы users: вход (ByLogin, ByID, FirstByRole) и админ-панель
// (Users, CreateUser, ChangeUser…). Повторяет правила таблицы: логин уникален без учёта регистра, в отделе один
// начальник, отдел только у начальника отдела, active и disabled_at идут парой. Журнал и поручения берёт из MemRepo.
type MemUsers struct {
	mu    sync.Mutex
	repo  *MemRepo
	users []memUser
	next  int
}

func NewMemUsers(repo *MemRepo) *MemUsers {
	m := &MemUsers{repo: repo, next: 1}
	repo.UserNameOf = m.nameOf
	return m
}

func (m *MemUsers) nameOf(id int) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.ID == id {
			return u.FullName
		}
	}
	return ""
}

// Add кладёт пользователя как есть (заготовка теста). ID 0 — следующий свободный; пароль хешируется.
func (m *MemUsers) Add(u models.UserRecord, password string) models.UserRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u.ID == 0 {
		u.ID = m.next
	}
	m.next = max(m.next, u.ID+1)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	u.Active = u.DisabledAt == nil
	m.users = append(m.users, memUser{UserRecord: u, Hash: string(hash)})
	return u
}

// Hash — хеш пароля пользователя (чтобы проверить, что хранится не пароль).
func (m *MemUsers) Hash(id int) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.ID == id {
			return u.Hash
		}
	}
	return ""
}

// Get возвращает запись пользователя.
func (m *MemUsers) Get(id int) (models.UserRecord, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.ID == id {
			return u.UserRecord, true
		}
	}
	return models.UserRecord{}, false
}

func credentials(u memUser) models.Credentials {
	return models.Credentials{
		User:         models.User{ID: u.ID, Login: u.Login, FullName: u.FullName, Role: u.Role, Department: u.Department, Disabled: !u.Active},
		PasswordHash: u.Hash,
	}
}

// --- вход ---

func (m *MemUsers) ByLogin(_ context.Context, login string) (models.Credentials, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if strings.EqualFold(u.Login, login) {
			return credentials(u), nil
		}
	}
	return models.Credentials{}, models.ErrNotFound
}

func (m *MemUsers) ByID(_ context.Context, id int) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.ID == id {
			return credentials(u).User, nil
		}
	}
	return models.User{}, models.ErrNotFound
}

func (m *MemUsers) FirstByRole(_ context.Context, role domain.Role) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Role == role && u.Active {
			return credentials(u).User, nil
		}
	}
	return models.User{}, models.ErrNotFound
}

// --- админ-панель ---

func (m *MemUsers) Users(context.Context) ([]models.UserRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.UserRecord, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, u.UserRecord)
	}
	slices.SortFunc(out, func(a, b models.UserRecord) int { return a.ID - b.ID })
	return out, nil
}

func (m *MemUsers) UserRecordByID(_ context.Context, id int) (models.UserRecord, error) {
	if u, ok := m.Get(id); ok {
		return u, nil
	}
	return models.UserRecord{}, models.ErrNotFound
}

func (m *MemUsers) UserHistory(_ context.Context, id int) ([]models.Event, error) {
	var out []models.Event
	for i, e := range m.repo.LogOf("user", id) {
		out = append(out, models.Event{ID: i + 1, Action: e.Action, Actor: fmt.Sprintf("user-%d", e.ActorID), Details: e.Details, At: e.At})
	}
	return out, nil
}

// Departments — отделы из MemRepo; начальник отдела — пользователь с ролью executor в этом отделе.
func (m *MemUsers) Departments(ctx context.Context) ([]models.Department, error) {
	list, err := m.repo.Departments(ctx)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range list {
		list[i].HeadID, list[i].Head = 0, ""
		for _, u := range m.users {
			if u.Role == domain.RoleExecutor && u.DepartmentID == list[i].ID {
				list[i].HeadID, list[i].Head = u.ID, u.FullName
			}
		}
	}
	return list, nil
}

// check — те же CHECK и UNIQUE, что в таблице users.
func (m *MemUsers) check(self int, u models.UserRecord) error {
	if (u.Role == domain.RoleExecutor) != (u.DepartmentID != 0) {
		return errors.New("CHECK: отдел только у начальника отдела")
	}
	if !u.Role.Valid() {
		return errors.New("CHECK: роль")
	}
	if u.Active != (u.DisabledAt == nil) {
		return errors.New("CHECK: active и disabled_at идут парой")
	}
	for _, o := range m.users {
		if o.ID == self {
			continue
		}
		if strings.EqualFold(o.Login, u.Login) {
			return models.ErrUserLoginTaken
		}
		if u.Role == domain.RoleExecutor && o.Role == domain.RoleExecutor && o.DepartmentID == u.DepartmentID {
			return models.ErrUserDepartmentTaken
		}
	}
	return nil
}

func (m *MemUsers) CreateUser(ctx context.Context, in models.NewUser) (int, error) {
	depts, _ := m.repo.Departments(ctx)
	m.mu.Lock()
	rec := models.UserRecord{
		ID: m.next, Login: in.Login, FullName: in.FullName, Role: in.Role, DepartmentID: in.DepartmentID,
		CreatedAt: in.At, Active: true,
	}
	for _, d := range depts {
		if d.ID == in.DepartmentID {
			rec.Department = d.Name
		}
	}
	if err := m.check(0, rec); err != nil {
		m.mu.Unlock()
		return 0, err
	}
	m.next++
	m.users = append(m.users, memUser{UserRecord: rec, Hash: in.PasswordHash})
	m.mu.Unlock()
	m.repo.AppendLog("user", rec.ID, in.Event)
	return rec.ID, nil
}

func (m *MemUsers) ChangeUser(ctx context.Context, id int, decide func(models.UserState) (models.UserChange, error)) error {
	depts, _ := m.repo.Departments(ctx)
	m.mu.Lock()
	idx := slices.IndexFunc(m.users, func(u memUser) bool { return u.ID == id })
	if idx < 0 {
		m.mu.Unlock()
		return models.ErrNotFound
	}
	cur := m.users[idx]
	st := models.UserState{UserRecord: cur.UserRecord, OpenAssignments: m.repo.OpenAssignmentsOf(id)}
	for _, u := range m.users {
		if u.Role == domain.RoleAdmin && u.Active && u.ID != id {
			st.OtherActiveAdmins++
		}
	}
	ch, err := decide(st)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	next := cur
	if ch.FullName != nil {
		next.FullName = *ch.FullName
	}
	if ch.Role != nil {
		next.Role = *ch.Role
	}
	if ch.DepartmentID != nil {
		next.DepartmentID, next.Department = *ch.DepartmentID, ""
		for _, d := range depts {
			if d.ID == *ch.DepartmentID {
				next.Department = d.Name
			}
		}
	}
	if ch.PasswordHash != nil {
		next.Hash = *ch.PasswordHash
	}
	if ch.Active != nil {
		next.Active = *ch.Active
		next.DisabledAt = nil
		if !next.Active {
			at := ch.At
			next.DisabledAt = &at
		}
	}
	if err := m.check(id, next.UserRecord); err != nil {
		m.mu.Unlock()
		return err
	}
	m.users[idx] = next
	m.mu.Unlock()
	m.repo.AppendLog("user", id, ch.Events...)
	return nil
}
