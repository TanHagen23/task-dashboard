package models

import "taskdashboard/internal/domain"

// User — то, что сервер знает о вошедшем и отдаёт фронту. Хеша пароля здесь нет намеренно.
type User struct {
	ID         int         `json:"id"`
	Login      string      `json:"login"`
	FullName   string      `json:"fullName"`
	Role       domain.Role `json:"role"`
	Department string      `json:"department,omitempty"`
	// Disabled — учётная запись отключена: войти и пользоваться сессией нельзя. Фронту не отдаётся.
	Disabled bool `json:"-"`
}

// Credentials нужны только для проверки пароля и наружу не отдаются.
type Credentials struct {
	User         User
	PasswordHash string
}
