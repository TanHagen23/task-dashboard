package models

import (
	"time"

	"taskdashboard/internal/domain"
)

// Project — проект: компания-партнёр, договор, этап, статус и процент исполнения (вводятся вручную).
// У проектов, заведённых до миграции 0004, отдел и даты могут быть пусты (DepartmentID = 0, StartOn/EndOn = nil).
// Assignments — сколько поручений привязано к проекту (архивные не считаются).
type Project struct {
	ID           int
	Name         string
	Partner      string
	Contract     string
	Stage        string
	DepartmentID int
	Department   string
	Status       string // domain.ProjectStatuses
	Progress     int
	StartOn      *time.Time
	EndOn        *time.Time
	Description  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Assignments  int
}

// ProjectData — поля проекта, которые вводит помощник (одинаковы при создании и правке).
type ProjectData struct {
	Name         string
	Partner      string
	Contract     string
	Stage        string
	DepartmentID int
	Status       string
	Progress     int
	StartOn      time.Time
	EndOn        time.Time
	Description  string
}

// NewProject — что записать при создании проекта одной транзакцией.
type NewProject struct {
	ProjectData
	At    time.Time
	Event NewEvent // project_created
}

// ProjectUpdate — что записать при правке проекта: все поля целиком и запись истории.
type ProjectUpdate struct {
	ProjectData
	At     time.Time
	Events []NewEvent // project_updated со списком изменений
}

// ProjectView — проект в ответе API (список, карточка).
type ProjectView struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Partner      string `json:"partner"`
	Contract     string `json:"contract"`
	Stage        string `json:"stage"`
	DepartmentID int    `json:"departmentId,omitempty"`
	Department   string `json:"department,omitempty"`
	Status       string `json:"status"`
	Progress     int    `json:"progress"`
	StartOn      string `json:"startOn,omitempty"` // ГГГГ-ММ-ДД
	EndOn        string `json:"endOn,omitempty"`
	// Deadline — метка у даты окончания (просрочено, сегодня, скоро); нет у завершённого проекта и у далёких сроков.
	Deadline    *domain.Deadline `json:"deadline,omitempty"`
	Description string           `json:"description"`
	UpdatedAt   string           `json:"updatedAt"` // RFC 3339, время Душанбе
	Assignments int              `json:"assignments"`
	// Allowed — что этот пользователь может сделать с проектом (project_edit); у начальника пусто.
	Allowed []domain.Command `json:"allowed"`
}

// ProjectDetail — карточка проекта: поля, связанные поручения (без архивных) и история изменений.
type ProjectDetail struct {
	ProjectView
	CreatedAt string               `json:"createdAt"`
	Items     []AssignmentListItem `json:"items"`
	History   []EventView          `json:"history"` // project_created, project_updated; details.changes = [{field,from,to}]
}

// DashboardProjects — блок «Проекты» на дашборде начальника.
type DashboardProjects struct {
	Total int `json:"total"`
	// Counts — сколько проектов в каждом статусе (все пять ключей есть всегда).
	Counts map[string]int `json:"counts"`
	// Nearest — до трёх незавершённых проектов с датой окончания, ближайшие первыми
	// (просроченные идут раньше всех: они ближе всего).
	Nearest []DashboardProject `json:"nearest"`
}

type DashboardProject struct {
	ID       int              `json:"id"`
	Name     string           `json:"name"`
	Status   string           `json:"status"`
	Progress int              `json:"progress"`
	EndOn    string           `json:"endOn"`
	Deadline *domain.Deadline `json:"deadline,omitempty"`
}
