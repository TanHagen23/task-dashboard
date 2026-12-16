// Package models содержит структуры, которыми обмениваются слои приложения.
package models

const (
	HealthOK       = "ok"
	HealthDegraded = "degraded"
	DBOK           = "ok"
	DBError        = "error"
)

// Health — состояние сервера и БД для GET /api/healthz.
type Health struct {
	Status    string `json:"status"`    // HealthOK | HealthDegraded
	DB        string `json:"db"`        // DBOK | DBError
	Migration string `json:"migration"` // последняя применённая версия
}
