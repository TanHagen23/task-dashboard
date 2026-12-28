package domain

import "regexp"

// Действия журнала над учётными записями (activity_log.entity_type = 'user').
// Пароль в записях не хранится никогда: ни открытый, ни хеш.
const (
	ActionUserCreated       = "user_created"
	ActionUserUpdated       = "user_updated"
	ActionUserPasswordReset = "user_password_reset"
	ActionUserDisabled      = "user_disabled"
	ActionUserEnabled       = "user_enabled"
)

// UserActions — действия над пользователями, в порядке жизни учётной записи.
var UserActions = []string{
	ActionUserCreated, ActionUserUpdated, ActionUserPasswordReset, ActionUserDisabled, ActionUserEnabled,
}

// Границы полей пользователя. Логин — латиница, цифры и «_»; пароль считается в байтах: bcrypt берёт не больше 72.
const (
	MinLoginLen    = 3
	MaxLoginLen    = 32
	MaxFullNameLen = 100 // в символах
	MinPasswordLen = 8
	MaxPasswordLen = 72 // в байтах
)

var loginPattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// ValidLogin проверяет состав и длину логина (регистр не важен, хранится строчными).
func ValidLogin(login string) bool {
	return len(login) >= MinLoginLen && len(login) <= MaxLoginLen && loginPattern.MatchString(login)
}
