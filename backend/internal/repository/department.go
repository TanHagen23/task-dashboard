package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"taskdashboard/internal/models"
)

// Departments — все отделы с начальником (исполнителем), по названию. Отдел без начальника тоже в списке.
func (r *AssignmentRepository) Departments(ctx context.Context) ([]models.Department, error) {
	rows, err := r.pool.Query(ctx, `SELECT d.id, d.name, COALESCE(u.id, 0), COALESCE(u.full_name, '')
		FROM departments d
		LEFT JOIN users u ON u.department_id = d.id AND u.role = 'executor'
		ORDER BY d.name, d.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Department, error) {
		var d models.Department
		err := row.Scan(&d.ID, &d.Name, &d.HeadID, &d.Head)
		return d, err
	})
}
