// Package repository — доступ к данным. Здесь живёт всё общение с БД.
package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"taskdashboard/internal/migrate"
)

type HealthRepository struct {
	pool *pgxpool.Pool
}

func NewHealthRepository(pool *pgxpool.Pool) *HealthRepository {
	return &HealthRepository{pool: pool}
}

// Ping проверяет, что БД отвечает.
func (r *HealthRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

// SchemaVersion возвращает последнюю применённую миграцию («» — ничего не применено).
func (r *HealthRepository) SchemaVersion(ctx context.Context) (string, error) {
	return migrate.Current(ctx, r.pool)
}
