package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"taskdashboard/internal/models"
)

type AssignmentRepository struct {
	pool *pgxpool.Pool
}

func NewAssignmentRepository(pool *pgxpool.Pool) *AssignmentRepository {
	return &AssignmentRepository{pool: pool}
}

// Поручения в БД лежат в таблице orders.
const selectAssignment = `SELECT o.id, o.number, o.title, g.full_name, a.full_name, COALESCE(d.name, ''),
		o.given_on, o.due_on, o.status, o.progress
	FROM orders o
	JOIN users g ON g.id = o.given_by
	JOIN users a ON a.id = o.assignee_id
	LEFT JOIN departments d ON d.id = a.department_id `

// Сначала неисполненные по возрастанию срока: просроченные оказываются наверху.
const orderAssignment = ` ORDER BY (o.status = 'done'), o.due_on, o.id`

func (r *AssignmentRepository) All(ctx context.Context) ([]models.Assignment, error) {
	return r.list(ctx, selectAssignment+orderAssignment)
}

func (r *AssignmentRepository) ByAssignee(ctx context.Context, userID int) ([]models.Assignment, error) {
	return r.list(ctx, selectAssignment+`WHERE o.assignee_id = $1`+orderAssignment, userID)
}

func (r *AssignmentRepository) list(ctx context.Context, sql string, args ...any) ([]models.Assignment, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Assignment, error) {
		var a models.Assignment
		err := row.Scan(&a.ID, &a.Number, &a.Title, &a.GivenBy, &a.Assignee, &a.Department,
			&a.GivenOn, &a.DueOn, &a.Status, &a.Progress)
		return a, err
	})
}
