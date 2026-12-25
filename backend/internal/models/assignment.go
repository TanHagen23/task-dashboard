package models

import (
	"time"

	"taskdashboard/internal/domain"
)

// Assignment — поручение, как оно читается из БД.
type Assignment struct {
	ID              int
	Number          string
	Title           string
	GivenBy         string
	CreatedBy       string
	AssigneeID      int
	Assignee        string
	Department      string
	GivenOn         time.Time
	DueOn           time.Time
	Status          domain.Status
	Progress        int
	AcceptedAt      *time.Time
	SubmittedAt     *time.Time
	CompletedAt     *time.Time
	DeadlineChanges int    // сколько раз переносили срок (по журналу)
	Evidence        string // для «на проверке»: текст последней сдачи, начало
	ArchivedAt      *time.Time
	ArchivedBy      string // кто перенёс в архив
	ProjectID       int    // 0 — без проекта
	Project         string // название проекта, к которому привязано поручение; пусто — без проекта
}

// AssignmentView — поручение в ответе API: с посчитанными просрочкой и сегментом.
type AssignmentView struct {
	ID         int           `json:"id"`
	Number     string        `json:"number"`
	Title      string        `json:"title"`
	GivenBy    string        `json:"givenBy"`
	Assignee   string        `json:"assignee"`
	Department string        `json:"department"`
	GivenOn    string        `json:"givenOn"` // ГГГГ-ММ-ДД
	DueOn      string        `json:"dueOn"`   // ГГГГ-ММ-ДД
	Status     domain.Status `json:"status"`
	Bucket     domain.Bucket `json:"bucket"`
	Overdue    bool          `json:"overdue"`
	// Deadline — метка у даты срока (просрочено, сегодня, скоро); нет — показывается просто дата.
	Deadline *domain.Deadline `json:"deadline,omitempty"`
	Progress int              `json:"progress"`
	// DeadlineChanges — сколько раз переносили срок; Evidence — начало текста сдачи (только «на проверке»).
	DeadlineChanges int    `json:"deadlineChanges"`
	Evidence        string `json:"evidence,omitempty"`
	// ArchivedAt — когда перенесено в архив (RFC 3339, время Душанбе); пусто — не в архиве.
	ArchivedAt string `json:"archivedAt,omitempty"`
	// Project — название проекта, если поручение привязано к проекту.
	Project   string `json:"project,omitempty"`
	ProjectID int    `json:"projectId,omitempty"`
}

// AssignmentListItem — строка списка: поручение и действия, доступные этому пользователю
// (по ним список показывает иконки; сервер всё равно проверит действие заново).
type AssignmentListItem struct {
	AssignmentView
	Allowed []domain.Command `json:"allowed"`
}
