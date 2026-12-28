package models

import (
	"time"

	"taskdashboard/internal/domain"
)

// UserRecord — учётная запись как её хранит БД, без хеша пароля. Из неё строится строка таблицы «Пользователи».
type UserRecord struct {
	ID           int
	Login        string
	FullName     string
	Role         domain.Role
	DepartmentID int // 0 — отдела нет
	Department   string
	CreatedAt    time.Time
	Active       bool
	DisabledAt   *time.Time
}

// UserState — запись вместе с тем, что нужно сервису для решения: незавершённые поручения пользователя
// и сколько ДРУГИХ активных администраторов. Репозиторий считает это внутри той же транзакции, где держит блокировку,
// поэтому два одновременных «отключить» не оставят систему без администратора.
type UserState struct {
	UserRecord
	OpenAssignments   int
	OtherActiveAdmins int
}

// UserData — поля формы пользователя после проверки. Логин — строчными.
type UserData struct {
	Login        string
	FullName     string
	Role         domain.Role
	DepartmentID int // 0 — отдела нет
}

// NewUser — создание: поля, хеш пароля (сам пароль до репозитория не доходит) и запись журнала.
type NewUser struct {
	UserData
	PasswordHash string
	At           time.Time
	Event        NewEvent
}

// UserChange — что записать пользователю. Пустые указатели — поле не меняется.
type UserChange struct {
	FullName     *string
	Role         *domain.Role
	DepartmentID *int // 0 — снять отдел
	PasswordHash *string
	Active       *bool
	At           time.Time
	Events       []NewEvent
}

// UserView — строка таблицы «Пользователи» в ответе API. Пароля и его хеша здесь нет.
type UserView struct {
	ID           int    `json:"id"`
	Login        string `json:"login"`
	FullName     string `json:"fullName"`
	Role         string `json:"role"`
	DepartmentID int    `json:"departmentId,omitempty"`
	Department   string `json:"department,omitempty"`
	CreatedAt    string `json:"createdAt"` // RFC 3339, время Душанбе
	Active       bool   `json:"active"`
	DisabledAt   string `json:"disabledAt,omitempty"`
	// Allowed — что вошедший администратор может сделать с этой записью (user_edit, user_reset_password,
	// user_disable или user_enable): по нему фронт рисует иконки.
	Allowed []domain.Command `json:"allowed"`
}

// UserList — ответ GET /api/users: пользователи и отделы для окна.
type UserList struct {
	Items       []UserView       `json:"items"`
	Departments []DepartmentName `json:"departments"`
	// Allowed — права на уровне страницы (user_create): по ним фронт показывает «Добавить».
	Allowed []domain.Command `json:"allowed"`
}

type DepartmentName struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// UserDetail — страница пользователя: поля и история действий над этой записью.
type UserDetail struct {
	UserView
	History []EventView `json:"history"` // user_created, user_updated, user_password_reset, user_disabled, user_enabled
	// Departments — для окна «Изменить» на этой странице.
	Departments []DepartmentName `json:"departments"`
}
