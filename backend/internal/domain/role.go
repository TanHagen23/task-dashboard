package domain

type Role string

const (
	RoleChief     Role = "chief"     // начальник Службы: просмотр, подтверждение и возврат сданных работ
	RoleAssistant Role = "assistant" // помощник: ведёт поручения и проекты
	RoleExecutor  Role = "executor"  // начальник отдела: только свои поручения
)

func (r Role) Valid() bool {
	switch r {
	case RoleChief, RoleAssistant, RoleExecutor:
		return true
	}
	return false
}
