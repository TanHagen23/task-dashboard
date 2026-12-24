package models

import "taskdashboard/internal/domain"

// Department — отдел и его начальник (исполнитель). HeadID = 0: начальника в системе нет.
type Department struct {
	ID     int
	Name   string
	HeadID int
	Head   string
}

// DepartmentStats — строка страницы «Отделы»: поручения отдела по непересекающимся сегментам
// (domain.BucketOf). Архивные не считаются. InWork — новые и в работе без просрочки.
type DepartmentStats struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Head     string `json:"head"`
	InWork   int    `json:"inWork"`
	InReview int    `json:"inReview"`
	Overdue  int    `json:"overdue"`
	Done     int    `json:"done"`
	Total    int    `json:"total"`
}

// Notification — строка колокольчика: поручение и почему о нём напоминают.
type Notification struct {
	Kind       NotificationKind `json:"kind"`
	ID         int              `json:"id"` // поручение
	Number     string           `json:"number"`
	Title      string           `json:"title"`
	Department string           `json:"department"`
	DueOn      string           `json:"dueOn"` // ГГГГ-ММ-ДД
	Deadline   *domain.Deadline `json:"deadline,omitempty"`
	Reason     string           `json:"reason,omitempty"` // причина возврата на доработку
}

type NotificationKind string

const (
	NotifyInReview NotificationKind = "in_review" // начальнику: ждёт решения
	NotifyOverdue  NotificationKind = "overdue"
	NotifyDueSoon  NotificationKind = "due_soon" // срок сегодня или через 1–3 дня
	NotifyNew      NotificationKind = "new"      // исполнителю: ещё не принято
	NotifyReturned NotificationKind = "returned" // исполнителю: возвращено на доработку
)

// Notifications — ответ GET /api/notifications. Count — число на значке, равно len(Items).
type Notifications struct {
	Count int            `json:"count"`
	Items []Notification `json:"items"`
}
