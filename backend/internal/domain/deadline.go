package domain

import "time"

// DeadlineKind — метка срока рядом с датой: «Просрочено N дн.», «Сегодня», «Осталось N дн.».
type DeadlineKind string

const (
	DeadlineOverdue DeadlineKind = "overdue" // срок прошёл, Days — на сколько дней
	DeadlineToday   DeadlineKind = "today"   // срок сегодня, Days = 0
	DeadlineSoon    DeadlineKind = "soon"    // до срока 1…SoonDays дней, Days — сколько осталось
)

// SoonDays — за сколько дней до срока поручение считается «скоро срок».
const SoonDays = 3

// Deadline — метка срока для ответа API. Дата сама по себе метки не даёт: только эти три случая.
type Deadline struct {
	Kind DeadlineKind `json:"kind"`
	Days int          `json:"days"`
}

// DaysBetween — сколько календарных дней от from до to (to раньше — отрицательное число).
// Даты календарные, 00:00 UTC (см. clock.Today), поэтому деление на сутки точное.
func DaysBetween(from, to time.Time) int {
	return int(to.Sub(from).Hours() / 24)
}

// DeadlineOf — метка срока. ok=false: метки нет (исполнено или до срока больше SoonDays дней).
// Просрочка считается как в IsOverdue: срок прошёл, а начальник ещё не подтвердил.
func DeadlineOf(s Status, due, today time.Time) (Deadline, bool) {
	if s == StatusDone {
		return Deadline{}, false
	}
	switch left := DaysBetween(today, due); {
	case left < 0:
		return Deadline{Kind: DeadlineOverdue, Days: -left}, true
	case left == 0:
		return Deadline{Kind: DeadlineToday}, true
	case left <= SoonDays:
		return Deadline{Kind: DeadlineSoon, Days: left}, true
	}
	return Deadline{}, false
}
