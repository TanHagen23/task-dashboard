// Package domain описывает правила поручений: статусы, переходы, просрочку.
package domain

import (
	"slices"
	"time"
)

type Status string

const (
	StatusNew        Status = "new"         // назначено, исполнитель ещё не прочитал
	StatusInProgress Status = "in_progress" // принято, идёт работа
	StatusInReview   Status = "in_review"   // сдано, ждёт решения начальника
	StatusDone       Status = "done"        // начальник подтвердил
)

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusInReview, StatusDone:
		return true
	}
	return false
}

// Переходы: «Принято», «Сдать на проверку», «Подтвердить исполнение», «Вернуть на доработку».
// Сдать можно и новое поручение: исполнитель мог выполнить его сразу, принятие тогда подразумевается.
var transitions = map[Status][]Status{
	StatusNew:        {StatusInProgress, StatusInReview},
	StatusInProgress: {StatusInReview},
	StatusInReview:   {StatusDone, StatusInProgress},
}

func CanTransition(from, to Status) bool {
	return slices.Contains(transitions[from], to)
}

// ProgressAllowed повторяет CHECK в БД: new — 0%, до подтверждения не больше 99%, done — ровно 100%.
func ProgressAllowed(s Status, p int) bool {
	switch s {
	case StatusNew:
		return p == 0
	case StatusInProgress, StatusInReview:
		return p >= 0 && p <= 99
	case StatusDone:
		return p == 100
	}
	return false
}

// IsOverdue: срок прошёл, а начальник ещё не подтвердил выполнение.
// Даты — календарные (время 00:00 UTC, см. clock.Today). Срок «сегодня» ещё не просрочен.
func IsOverdue(s Status, due, today time.Time) bool {
	return s != StatusDone && due.Before(today)
}

// Bucket — сегмент дашборда. Сегменты не пересекаются, сумма равна числу поручений.
type Bucket string

const (
	BucketDone       Bucket = "done"
	BucketInReview   Bucket = "in_review"
	BucketOverdue    Bucket = "overdue"
	BucketNew        Bucket = "new"
	BucketInProgress Bucket = "in_progress"
)

// BucketOf: приоритет done → in_review → overdue → new → in_progress.
// «На проверке» выше «просрочено»: мяч у начальника, и это его единственное действие,
// такое поручение нельзя прятать в другой сегмент. Просрочку в строке всё равно показывает IsOverdue.
func BucketOf(s Status, due, today time.Time) Bucket {
	switch {
	case s == StatusDone:
		return BucketDone
	case s == StatusInReview:
		return BucketInReview
	case IsOverdue(s, due, today):
		return BucketOverdue
	case s == StatusNew:
		return BucketNew
	default:
		return BucketInProgress
	}
}

// Действия в журнале событий (activity_log.action).
const (
	ActionAssignmentCreated         = "order_created"
	ActionAssignmentAccepted        = "order_accepted"
	ActionAssignmentProgressChanged = "order_progress_changed"
	ActionAssignmentSubmitted       = "order_submitted"
	ActionAssignmentApproved        = "order_approved"
	ActionAssignmentReturned        = "order_returned"
	ActionAssignmentDeadlineChanged = "order_deadline_changed"
	ActionAssignmentArchived        = "order_archived"
	ActionAssignmentUnarchived      = "order_unarchived"
)

// JournalActions — действия, по которым можно отобрать «Журнал действий», в порядке жизни поручения.
var JournalActions = []string{
	ActionAssignmentCreated, ActionAssignmentAccepted, ActionAssignmentProgressChanged,
	ActionAssignmentSubmitted, ActionAssignmentReturned, ActionAssignmentApproved,
	ActionAssignmentDeadlineChanged, ActionAssignmentArchived, ActionAssignmentUnarchived,
	ActionAssignmentProjectChanged, ActionProjectCreated, ActionProjectUpdated,
	ActionUserCreated, ActionUserUpdated, ActionUserPasswordReset, ActionUserDisabled, ActionUserEnabled,
}

// DashboardWeeks — сколько ближайших недель показывает дашборд.
const DashboardWeeks = 4

// WeekIndex говорит, в какую из ближайших недель попадает срок (0…3).
// Неделя — 7 дней подряд, первая начинается сегодня. ok=false: срок уже прошёл или дальше.
// Даты календарные, как в IsOverdue.
func WeekIndex(due, today time.Time) (week int, ok bool) {
	if due.Before(today) || !due.Before(today.AddDate(0, 0, 7*DashboardWeeks)) {
		return 0, false
	}
	return int(due.Sub(today).Hours()/24) / 7, true
}
