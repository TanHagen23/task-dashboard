package domain

type Role string

const (
	RoleChief     Role = "chief"     // начальник Службы: просмотр, подтверждение и возврат сданных работ
	RoleAssistant Role = "assistant" // помощник: ведёт поручения и проекты
	RoleExecutor  Role = "executor"  // начальник отдела: только свои поручения
	RoleAdmin     Role = "admin"     // администратор: только учётные записи («Пользователи»), к поручениям доступа нет
)

// Roles — все роли в порядке, в котором их показывает форма пользователя.
var Roles = []Role{RoleChief, RoleAssistant, RoleExecutor, RoleAdmin}

func (r Role) Valid() bool {
	switch r {
	case RoleChief, RoleAssistant, RoleExecutor, RoleAdmin:
		return true
	}
	return false
}
