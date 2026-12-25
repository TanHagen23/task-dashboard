package models

import "time"

// Project — проект: компания-партнёр, договор, этап, статус и процент исполнения (вводятся вручную).
// Assignments — сколько поручений привязано к проекту (архивные не считаются).
type Project struct {
	ID          int
	Name        string
	Partner     string
	Contract    string
	Stage       string
	Status      string // on_track | delayed | at_risk
	Progress    int
	UpdatedAt   time.Time
	Assignments int
}

// ProjectView — строка страницы «Проекты» в ответе API.
type ProjectView struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Partner     string `json:"partner"`
	Contract    string `json:"contract"`
	Stage       string `json:"stage"`
	Status      string `json:"status"`
	Progress    int    `json:"progress"`
	UpdatedAt   string `json:"updatedAt"` // RFC 3339, время Душанбе
	Assignments int    `json:"assignments"`
}
