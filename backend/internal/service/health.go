// Package service — бизнес-логика. Знает о правилах, но не о HTTP и не о SQL.
package service

import (
	"context"
	"time"

	"taskdashboard/internal/models"
)

const healthTimeout = 2 * time.Second

type healthRepo interface {
	Ping(ctx context.Context) error
	SchemaVersion(ctx context.Context) (string, error)
}

type HealthService struct {
	repo healthRepo
}

func NewHealthService(repo healthRepo) *HealthService {
	return &HealthService{repo: repo}
}

// Check возвращает состояние БД и версию схемы. Любой сбой даёт HealthDegraded.
func (s *HealthService) Check(ctx context.Context) models.Health {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()

	if err := s.repo.Ping(ctx); err != nil {
		return models.Health{Status: models.HealthDegraded, DB: models.DBError}
	}
	version, err := s.repo.SchemaVersion(ctx)
	if err != nil {
		return models.Health{Status: models.HealthDegraded, DB: models.DBError}
	}
	return models.Health{Status: models.HealthOK, DB: models.DBOK, Migration: version}
}
