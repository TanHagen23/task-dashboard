package models

import (
	"time"

	"taskdashboard/internal/domain"
)

// ActivityFilter — отбор записей «Журнала действий». Пустые поля не ограничивают.
type ActivityFilter struct {
	Action     string     // одно из domain.JournalActions
	AssigneeID int        // поручения этого исполнителя
	From       *time.Time // с этого момента включительно
	Until      *time.Time // до этого момента, не включая
	Query      string     // строчными, «ё» заменено на «е»: номер, суть, кто, причина
	Limit      int
	Offset     int
}

// ActivityRow — запись журнала с поручением, к которому она относится.
type ActivityRow struct {
	ID           int64
	At           time.Time
	Actor        string
	ActorRole    domain.Role
	Action       string
	Details      map[string]any
	AssignmentID int // 0 — запись не о поручении
	Number       string
	Title        string
	Archived     bool
	ProjectID    int // 0 — запись не о проекте
	ProjectName  string
	UserID       int // 0 — запись не о пользователе (учётной записи)
	UserName     string
}

// ActivityView — строка журнала в ответе API.
type ActivityView struct {
	ID           int64          `json:"id"`
	At           string         `json:"at"` // RFC 3339, время Душанбе
	Actor        string         `json:"actor"`
	ActorRole    domain.Role    `json:"actorRole"`
	Action       string         `json:"action"`
	Details      map[string]any `json:"details"` // {from,to,reason}, {reason}, {file}, {implicit}
	AssignmentID int            `json:"assignmentId,omitempty"`
	Number       string         `json:"number,omitempty"`
	Title        string         `json:"title,omitempty"`
	Archived     bool           `json:"archived,omitempty"`
	ProjectID    int            `json:"projectId,omitempty"`
	ProjectName  string         `json:"project,omitempty"`
	// UserID и UserName — над кем действие (user_created…): у начальника и помощника в журнале это текст без ссылки,
	// страница пользователя им недоступна.
	UserID   int    `json:"userId,omitempty"`
	UserName string `json:"user,omitempty"`
}

// ActivityPage — ответ GET /api/activity: одна страница журнала, всего записей по фильтру
// и исполнители для фильтра.
type ActivityPage struct {
	Items     []ActivityView `json:"items"`
	Total     int            `json:"total"`
	Page      int            `json:"page"`
	PageSize  int            `json:"pageSize"`
	Actions   []string       `json:"actions"`
	Executors []Person       `json:"executors"`
}
