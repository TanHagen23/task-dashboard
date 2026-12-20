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
	Progress   int           `json:"progress"`
	// DeadlineChanges — сколько раз переносили срок; Evidence — начало текста сдачи (только «на проверке»).
	DeadlineChanges int    `json:"deadlineChanges"`
	Evidence        string `json:"evidence,omitempty"`
}
