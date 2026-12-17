package models

import (
	"time"

	"taskdashboard/internal/domain"
)

// Assignment — поручение, как оно читается из БД.
type Assignment struct {
	ID         int
	Number     string
	Title      string
	GivenBy    string
	Assignee   string
	Department string
	GivenOn    time.Time
	DueOn      time.Time
	Status     domain.Status
	Progress   int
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
}
