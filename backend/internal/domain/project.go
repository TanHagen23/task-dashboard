package domain

import "slices"

// Статусы проекта. Вводятся вручную, из поручений не считаются.
const (
	ProjectOnTrack   = "on_track"  // по плану
	ProjectInWork    = "in_work"   // в работе
	ProjectDelayed   = "delayed"   // задержка
	ProjectAtRisk    = "at_risk"   // риск
	ProjectCompleted = "completed" // завершён
)

// ProjectStatuses — в порядке, в котором их показывает форма.
var ProjectStatuses = []string{ProjectOnTrack, ProjectInWork, ProjectDelayed, ProjectAtRisk, ProjectCompleted}

func ValidProjectStatus(s string) bool { return slices.Contains(ProjectStatuses, s) }

// Действия журнала по проектам.
const (
	ActionProjectCreated           = "project_created"
	ActionProjectUpdated           = "project_updated"
	ActionAssignmentProjectChanged = "order_project_changed" // у поручения сменили или сняли проект
)

// Проект в работе, пока не завершён: у завершённого нет метки срока и он не попадает в «ближайшие» на дашборде.
func ProjectActive(status string) bool { return status != ProjectCompleted }

// Границы процента проекта: вводится вручную, 100 допустим и без «подтверждения».
const MaxProjectProgress = 100

func ValidProjectProgress(p int) bool { return p >= 0 && p <= MaxProjectProgress }
