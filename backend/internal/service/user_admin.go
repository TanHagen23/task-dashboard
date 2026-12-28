package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type userAdminRepo interface {
	Users(ctx context.Context) ([]models.UserRecord, error)
	UserRecordByID(ctx context.Context, id int) (models.UserRecord, error)
	UserHistory(ctx context.Context, id int) ([]models.Event, error)
	Departments(ctx context.Context) ([]models.Department, error)
	CreateUser(ctx context.Context, in models.NewUser) (int, error)
	// ChangeUser меняет запись одной транзакцией: блокирует её (и администраторов), decide видит текущее состояние
	// и решает, что записать, либо отказывает (в БД тогда ничего не меняется).
	ChangeUser(ctx context.Context, id int, decide func(models.UserState) (models.UserChange, error)) error
}

// UserService — «Пользователи»: учётные записи ведёт только администратор. К поручениям, проектам, дашборду
// и журналу у него доступа нет (это проверяют router и сервисы этих разделов).
type UserService struct {
	repo  userAdminRepo
	clock clock.Clock
	cost  int // стоимость bcrypt
}

func NewUserService(repo userAdminRepo, clk clock.Clock) *UserService {
	return &UserService{repo: repo, clock: clk, cost: bcrypt.DefaultCost}
}

func canManageUsers(actor models.User) bool {
	return domain.RoleMay(domain.CommandUserCreate, actor.Role)
}

// List — все пользователи (и отключённые) и отделы для окна.
func (s *UserService) List(ctx context.Context, actor models.User) (models.UserList, error) {
	if !canManageUsers(actor) {
		return models.UserList{}, models.ErrForbidden
	}
	users, err := s.repo.Users(ctx)
	if err != nil {
		return models.UserList{}, err
	}
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return models.UserList{}, err
	}
	out := models.UserList{
		Items:       make([]models.UserView, 0, len(users)),
		Departments: make([]models.DepartmentName, 0, len(departments)),
		Allowed:     []domain.Command{domain.CommandUserCreate},
	}
	activeAdmins := countActiveAdmins(users)
	for _, u := range users {
		out.Items = append(out.Items, userView(u, actor, activeAdmins))
	}
	for _, d := range departments {
		out.Departments = append(out.Departments, models.DepartmentName{ID: d.ID, Name: d.Name})
	}
	return out, nil
}

// Detail — страница пользователя: поля и история действий над ним (это единственное место, где администратор видит журнал).
func (s *UserService) Detail(ctx context.Context, actor models.User, id int) (models.UserDetail, error) {
	if !canManageUsers(actor) {
		return models.UserDetail{}, models.ErrForbidden
	}
	users, err := s.repo.Users(ctx)
	if err != nil {
		return models.UserDetail{}, err
	}
	var rec *models.UserRecord
	for i := range users {
		if users[i].ID == id {
			rec = &users[i]
		}
	}
	if rec == nil {
		return models.UserDetail{}, models.ErrNotFound
	}
	history, err := s.repo.UserHistory(ctx, id)
	if err != nil {
		return models.UserDetail{}, err
	}
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return models.UserDetail{}, err
	}
	d := models.UserDetail{
		UserView: userView(*rec, actor, countActiveAdmins(users)),
		History:  make([]models.EventView, 0, len(history)), Departments: make([]models.DepartmentName, 0, len(departments)),
	}
	for _, dep := range departments {
		d.Departments = append(d.Departments, models.DepartmentName{ID: dep.ID, Name: dep.Name})
	}
	for _, e := range history {
		if e.Details == nil {
			e.Details = map[string]any{}
		}
		d.History = append(d.History, models.EventView{ID: e.ID, Action: e.Action, Actor: e.Actor, Details: e.Details, At: stampTime(e.At)})
	}
	return d, nil
}

func countActiveAdmins(users []models.UserRecord) int {
	n := 0
	for _, u := range users {
		if u.Role == domain.RoleAdmin && u.Active {
			n++
		}
	}
	return n
}

func userView(u models.UserRecord, actor models.User, activeAdmins int) models.UserView {
	v := models.UserView{
		ID: u.ID, Login: u.Login, FullName: u.FullName, Role: string(u.Role),
		DepartmentID: u.DepartmentID, Department: u.Department,
		CreatedAt: stampTime(u.CreatedAt), Active: u.Active, DisabledAt: stamp(u.DisabledAt),
		Allowed: []domain.Command{}, // в JSON пустой список, а не null
	}
	if !canManageUsers(actor) {
		return v
	}
	v.Allowed = append(v.Allowed, domain.CommandUserEdit, domain.CommandUserResetPassword)
	switch {
	case !u.Active:
		v.Allowed = append(v.Allowed, domain.CommandUserEnable)
	case u.ID == actor.ID, u.Role == domain.RoleAdmin && activeAdmins <= 1:
		// себя и последнего администратора отключить нельзя: кнопки нет (сервер откажет и без неё)
	default:
		v.Allowed = append(v.Allowed, domain.CommandUserDisable)
	}
	return v
}

// UserInput — поля окна «Новый пользователь» как их прислал клиент.
type UserInput struct {
	FullName     string
	Login        string
	Password     string
	Role         string
	DepartmentID int
}

// Create заводит пользователя. Пароль хешируется здесь и дальше не уходит: ни в репозиторий открытым, ни в журнал.
func (s *UserService) Create(ctx context.Context, actor models.User, in UserInput) (int, error) {
	if !domain.RoleMay(domain.CommandUserCreate, actor.Role) {
		return 0, models.ErrForbidden
	}
	login, err := validLogin(in.Login)
	if err != nil {
		return 0, err
	}
	name, err := validFullName(in.FullName)
	if err != nil {
		return 0, err
	}
	if err := validPassword(in.Password); err != nil {
		return 0, err
	}
	role := domain.Role(in.Role)
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return 0, err
	}
	if err := checkRoleDepartment(role, in.DepartmentID, departments, 0); err != nil {
		return 0, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.cost)
	if err != nil {
		return 0, err
	}
	now := s.clock.Now()
	details := map[string]any{"login": login, "role": string(role)}
	if dept := departmentName(departments, in.DepartmentID); dept != "" {
		details["department"] = dept
	}
	return s.repo.CreateUser(ctx, models.NewUser{
		UserData:     models.UserData{Login: login, FullName: name, Role: role, DepartmentID: in.DepartmentID},
		PasswordHash: string(hash), At: now,
		Event: models.NewEvent{Action: domain.ActionUserCreated, ActorID: actor.ID, At: now, Details: details},
	})
}

// UserEditInput — поля окна «Изменить». Логин не меняется: по нему человек входит и его знают в журнале.
type UserEditInput struct {
	FullName     string
	Role         string
	DepartmentID int
}

// userChange — одна строка истории правки; значения без пароля и без хеша.
type userChange struct {
	Field string `json:"field"`
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
}

// Update меняет ФИО, роль и отдел. Что изменилось, остаётся в истории пользователя.
func (s *UserService) Update(ctx context.Context, actor models.User, id int, in UserEditInput) error {
	if !domain.RoleMay(domain.CommandUserEdit, actor.Role) {
		return models.ErrForbidden
	}
	name, err := validFullName(in.FullName)
	if err != nil {
		return err
	}
	role := domain.Role(in.Role)
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return err
	}
	if err := checkRoleDepartment(role, in.DepartmentID, departments, id); err != nil {
		return err
	}
	now := s.clock.Now()
	return s.repo.ChangeUser(ctx, id, func(cur models.UserState) (models.UserChange, error) {
		if cur.ID == actor.ID && role != cur.Role {
			return models.UserChange{}, models.ErrUserSelfRole
		}
		var changes []userChange
		add := func(field, from, to string) {
			if from != to {
				changes = append(changes, userChange{Field: field, From: from, To: to})
			}
		}
		add("fullName", cur.FullName, name)
		add("role", string(cur.Role), string(role))
		add("department", cur.Department, departmentName(departments, in.DepartmentID))
		if len(changes) == 0 {
			return models.UserChange{}, models.ErrUserNoChanges
		}
		if cur.Role == domain.RoleAdmin && cur.Active && role != domain.RoleAdmin && cur.OtherActiveAdmins == 0 {
			return models.UserChange{}, models.ErrUserLastAdmin
		}
		// начальника отдела с незавершёнными поручениями не понижают и не переводят в другой отдел
		if cur.Role == domain.RoleExecutor && (role != domain.RoleExecutor || in.DepartmentID != cur.DepartmentID) && cur.OpenAssignments > 0 {
			return models.UserChange{}, models.ErrUserOpenAssignments
		}
		return models.UserChange{
			FullName: &name, Role: &role, DepartmentID: &in.DepartmentID, At: now,
			Events: []models.NewEvent{{Action: domain.ActionUserUpdated, ActorID: actor.ID, At: now, Details: map[string]any{"changes": changes}}},
		}, nil
	})
}

// ResetPassword задаёт пользователю новый пароль. Старый не нужен и не показывается; в журнал идёт только факт.
func (s *UserService) ResetPassword(ctx context.Context, actor models.User, id int, password string) error {
	if !domain.RoleMay(domain.CommandUserResetPassword, actor.Role) {
		return models.ErrForbidden
	}
	if err := validPassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return err
	}
	h := string(hash)
	now := s.clock.Now()
	return s.repo.ChangeUser(ctx, id, func(models.UserState) (models.UserChange, error) {
		return models.UserChange{
			PasswordHash: &h, At: now,
			Events: []models.NewEvent{{Action: domain.ActionUserPasswordReset, ActorID: actor.ID, At: now}},
		}, nil
	})
}

// Disable отключает учётную запись: войти нельзя, действующая сессия перестаёт работать сразу.
// Записи пользователя в поручениях и журнале остаются.
func (s *UserService) Disable(ctx context.Context, actor models.User, id int) error {
	if !domain.RoleMay(domain.CommandUserDisable, actor.Role) {
		return models.ErrForbidden
	}
	now := s.clock.Now()
	return s.repo.ChangeUser(ctx, id, func(cur models.UserState) (models.UserChange, error) {
		switch {
		case cur.ID == actor.ID:
			return models.UserChange{}, models.ErrUserSelfDisable
		case !cur.Active:
			return models.UserChange{}, models.ErrUserAlreadyDisabled
		case cur.Role == domain.RoleAdmin && cur.OtherActiveAdmins == 0:
			return models.UserChange{}, models.ErrUserLastAdmin
		case cur.Role == domain.RoleExecutor && cur.OpenAssignments > 0:
			return models.UserChange{}, models.ErrUserOpenAssignments
		}
		off := false
		return models.UserChange{
			Active: &off, At: now,
			Events: []models.NewEvent{{Action: domain.ActionUserDisabled, ActorID: actor.ID, At: now}},
		}, nil
	})
}

// Enable включает отключённую учётную запись.
func (s *UserService) Enable(ctx context.Context, actor models.User, id int) error {
	if !domain.RoleMay(domain.CommandUserEnable, actor.Role) {
		return models.ErrForbidden
	}
	now := s.clock.Now()
	return s.repo.ChangeUser(ctx, id, func(cur models.UserState) (models.UserChange, error) {
		if cur.Active {
			return models.UserChange{}, models.ErrUserAlreadyActive
		}
		on := true
		return models.UserChange{
			Active: &on, At: now,
			Events: []models.NewEvent{{Action: domain.ActionUserEnabled, ActorID: actor.ID, At: now}},
		}, nil
	})
}

// --- проверки полей ---

// validLogin: латиница, цифры и «_», 3–32 знака; хранится строчными, повтор без учёта регистра — отказ в БД.
func validLogin(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", models.ErrUserLoginRequired
	}
	if !domain.ValidLogin(v) {
		return "", models.ErrUserLoginInvalid
	}
	return strings.ToLower(v), nil
}

// validFullName: непустое, до 100 знаков; повторные пробелы внутри схлопываются.
func validFullName(v string) (string, error) {
	v = strings.Join(strings.Fields(v), " ")
	if v == "" {
		return "", models.ErrUserNameRequired
	}
	if utf8.RuneCountInString(v) > domain.MaxFullNameLen {
		return "", models.ErrUserNameTooLong
	}
	return v, nil
}

// validPassword: не короче 8 знаков и не длиннее 72 байт (дальше bcrypt не читает). Пробелы по краям — часть пароля.
func validPassword(v string) error {
	if utf8.RuneCountInString(v) < domain.MinPasswordLen {
		return models.ErrUserPasswordShort
	}
	if len(v) > domain.MaxPasswordLen {
		return models.ErrUserPasswordLong
	}
	return nil
}

// checkRoleDepartment: отдел обязателен у начальника отдела и запрещён у остальных (так же в CHECK таблицы);
// в отделе один начальник. self — номер правимого пользователя (0 при создании): он сам отдел не занимает.
func checkRoleDepartment(role domain.Role, departmentID int, departments []models.Department, self int) error {
	if !role.Valid() {
		return models.ErrUserRoleInvalid
	}
	if role != domain.RoleExecutor {
		if departmentID != 0 {
			return models.ErrUserDepartmentNotUsed
		}
		return nil
	}
	if departmentID == 0 {
		return models.ErrUserDepartmentNeeded
	}
	for _, d := range departments {
		if d.ID != departmentID {
			continue
		}
		if d.HeadID != 0 && d.HeadID != self {
			return models.ErrUserDepartmentTaken
		}
		return nil
	}
	return models.ErrUserDepartmentInvalid
}
