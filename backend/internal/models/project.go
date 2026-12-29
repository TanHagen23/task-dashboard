package models

import (
	"time"

	"taskdashboard/internal/domain"
)

// Project — проект: компания-партнёр, договор, этап, статус и процент исполнения (вводятся вручную).
// У проектов, заведённых до миграции 0004, отдел и даты могут быть пусты (DepartmentID = 0, StartOn/EndOn = nil).
// Assignments — сколько поручений привязано к проекту (архивные не считаются).
type Project struct {
	ID            int
	Name          string
	Partner       string
	Contract      string
	ContractUntil *time.Time // срок договора; необязателен
	Stage         string
	DepartmentID  int
	Department    string
	Head          string // ответственный: начальник отдела проекта; пусто, если отдела или начальника нет
	Status        string // domain.ProjectStatuses
	Progress      int
	StartOn       *time.Time
	EndOn         *time.Time
	Description   string
	CreatedAt     time.Time
	UpdatedAt     time.Time // последнее изменение проекта: по журналу (project_created, project_updated)
	Assignments   int
}

// ProjectData — поля проекта, которые вводит помощник (одинаковы при создании и правке).
type ProjectData struct {
	Name          string
	Partner       string
	Contract      string
	ContractUntil *time.Time // срок договора; nil — не указан
	Stage         string
	DepartmentID  int
	Status        string
	Progress      int
	StartOn       time.Time
	EndOn         time.Time
	Description   string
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
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Partner       string `json:"partner"`
	Contract      string `json:"contract"`
	ContractUntil string `json:"contractUntil,omitempty"` // ГГГГ-ММ-ДД; пусто, если срок не указан
	Stage         string `json:"stage"`
	DepartmentID  int    `json:"departmentId,omitempty"`
	Department    string `json:"department,omitempty"`
	// Head — ответственный: начальник отдела проекта («Имя · отдел» собирает фронт).
	Head     string `json:"head,omitempty"`
	Status   string `json:"status"`
	Progress int    `json:"progress"`
	StartOn  string `json:"startOn,omitempty"` // ГГГГ-ММ-ДД
	EndOn    string `json:"endOn,omitempty"`
	// Deadline — метка у даты окончания (просрочено, сегодня, скоро); нет у завершённого проекта и у далёких сроков.
	Deadline    *domain.Deadline `json:"deadline,omitempty"`
	Description string           `json:"description"`
	UpdatedAt   string           `json:"updatedAt"` // «Последнее обновление»: дата последнего изменения проекта по журналу, RFC 3339, время Душанбе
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

// DashboardProjects — блок «Проекты и компании» на дашборде начальника и число в верхней карточке «Проекты».
type DashboardProjects struct {
	Total int `json:"total"`
	// Active — проекты не в статусе «завершён»; Partners — сколько разных компаний-партнёров у этих проектов.
	Active   int `json:"active"`
	Partners int `json:"partners"`
	// Counts — сколько проектов в каждом статусе (все пять ключей есть всегда).
	Counts map[string]int `json:"counts"`
	// Items — незавершённые проекты для таблицы: сначала с ближайшей датой окончания (просроченные раньше всех),
	// без даты в конце; не больше восьми строк.
	Items []DashboardProject `json:"items"`
}

type DashboardProject struct {
	ID       int              `json:"id"`
	Name     string           `json:"name"`
	Partner  string           `json:"partner"`
	Status   string           `json:"status"`
	Progress int              `json:"progress"`
	EndOn    string           `json:"endOn,omitempty"`
	Deadline *domain.Deadline `json:"deadline,omitempty"`
}
