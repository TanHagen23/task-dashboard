package domain

// Command — действие над поручением. Кто и когда его может выполнить, решают правила ниже:
// их используют и сервер (проверка), и ответ API (какие кнопки показать).
type Command string

const (
	CommandCreate   Command = "create"   // помощник заводит поручение
	CommandAccept   Command = "accept"   // «Принято»: новое → в работе
	CommandProgress Command = "progress" // «Обновить прогресс»
	CommandSubmit   Command = "submit"   // «Сдать на проверку»
	CommandApprove  Command = "approve"  // «Подтвердить исполнение»
	CommandReturn   Command = "return"   // «Вернуть на доработку»
	CommandPostpone Command = "postpone" // «Перенести срок»
	// Архив: исполненное поручение убирается из списков и с дашборда, но не удаляется.
	CommandArchive   Command = "archive"   // «В архив»
	CommandUnarchive Command = "unarchive" // «Вернуть из архива»
	// Проект у поручения: «Сменить проект» или снять его.
	CommandProject Command = "project"
	// Проекты: заводит и правит только помощник. Это не действия над поручением (в Available их нет),
	// но роль и права описаны тут же, а список allowed у проекта строится из них.
	CommandProjectCreate Command = "project_create"
	CommandProjectEdit   Command = "project_edit"
	// Пользователи: только администратор. В Available их нет; список allowed у пользователя строится из этих команд.
	CommandUserCreate        Command = "user_create"
	CommandUserEdit          Command = "user_edit"
	CommandUserResetPassword Command = "user_reset_password"
	CommandUserDisable       Command = "user_disable"
	CommandUserEnable        Command = "user_enable"
)

// MaxProgress — до подтверждения начальником процент не больше 99.
const MaxProgress = 99

func ValidProgress(p int) bool { return p >= 0 && p <= MaxProgress }

// RoleMay: может ли роль в принципе выполнять команду.
func RoleMay(c Command, r Role) bool {
	switch c {
	case CommandAccept, CommandProgress, CommandSubmit:
		return r == RoleExecutor
	case CommandApprove, CommandReturn:
		return r == RoleChief
	case CommandCreate, CommandPostpone, CommandArchive, CommandUnarchive, CommandProject,
		CommandProjectCreate, CommandProjectEdit:
		return r == RoleAssistant
	case CommandUserCreate, CommandUserEdit, CommandUserResetPassword, CommandUserDisable, CommandUserEnable:
		return r == RoleAdmin
	}
	return false
}

// StatusAllows: допустима ли команда в этом статусе.
func StatusAllows(c Command, s Status) bool {
	switch c {
	case CommandAccept:
		return s == StatusNew && CanTransition(s, StatusInProgress)
	case CommandProgress:
		return s == StatusInProgress
	case CommandSubmit:
		return CanTransition(s, StatusInReview)
	case CommandApprove:
		return CanTransition(s, StatusDone)
	case CommandReturn:
		return s == StatusInReview && CanTransition(s, StatusInProgress)
	case CommandPostpone:
		return s != StatusDone
	case CommandArchive, CommandUnarchive:
		return s == StatusDone
	case CommandProject:
		return true // в любом статусе; архивное поручение не меняется (ArchiveAllows)
	}
	return false
}

// ArchiveAllows: в архиве доступен только возврат из архива, вне архива — всё, кроме него.
func ArchiveAllows(c Command, archived bool) bool {
	return (c == CommandUnarchive) == archived
}

// NextStatus — статус после команды, меняющей статус.
func NextStatus(c Command) (Status, bool) {
	switch c {
	case CommandAccept, CommandReturn:
		return StatusInProgress, true
	case CommandSubmit:
		return StatusInReview, true
	case CommandApprove:
		return StatusDone, true
	}
	return "", false
}

var allCommands = []Command{
	CommandAccept, CommandProgress, CommandSubmit, CommandApprove, CommandReturn, CommandPostpone,
	CommandArchive, CommandUnarchive, CommandProject,
}

// Available — команды, которые эта роль может выполнить над поручением прямо сейчас.
// isAssignee: поручение назначено именно этому исполнителю; archived: поручение в архиве.
func Available(role Role, isAssignee bool, s Status, archived bool) []Command {
	out := []Command{} // в JSON пустой список, а не null
	for _, c := range allCommands {
		if !RoleMay(c, role) || !StatusAllows(c, s) || !ArchiveAllows(c, archived) {
			continue
		}
		if role == RoleExecutor && !isAssignee {
			continue
		}
		out = append(out, c)
	}
	return out
}
