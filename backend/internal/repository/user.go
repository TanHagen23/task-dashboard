package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const selectUser = `SELECT u.id, u.login, u.full_name, u.role, COALESCE(d.name, ''), u.password_hash, NOT u.active
	FROM users u LEFT JOIN departments d ON d.id = u.department_id `

func (r *UserRepository) one(ctx context.Context, where string, arg any) (models.Credentials, error) {
	var c models.Credentials
	err := r.pool.QueryRow(ctx, selectUser+where, arg).Scan(
		&c.User.ID, &c.User.Login, &c.User.FullName, &c.User.Role, &c.User.Department, &c.PasswordHash, &c.User.Disabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Credentials{}, models.ErrNotFound
	}
	return c, err
}

func (r *UserRepository) ByLogin(ctx context.Context, login string) (models.Credentials, error) {
	// логин без учёта регистра: так же уникален (индекс users_login_ci_key)
	return r.one(ctx, `WHERE lower(u.login) = lower($1)`, login)
}

func (r *UserRepository) ByID(ctx context.Context, id int) (models.User, error) {
	c, err := r.one(ctx, `WHERE u.id = $1`, id)
	return c.User, err
}

// FirstByRole нужен быстрому входу в dev-режиме; отключённых пропускает.
func (r *UserRepository) FirstByRole(ctx context.Context, role domain.Role) (models.User, error) {
	c, err := r.one(ctx, `WHERE u.role = $1 AND u.active ORDER BY u.id LIMIT 1`, string(role))
	return c.User, err
}
