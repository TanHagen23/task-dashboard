package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"taskdashboard/internal/models"
)

// Projects — все проекты: сначала те, где что-то не так (риск, задержка), затем по названию.
// Поручения считаются без архивных.
func (r *AssignmentRepository) Projects(ctx context.Context) ([]models.Project, error) {
	rows, err := r.pool.Query(ctx, `SELECT p.id, p.name, p.partner, p.contract, p.stage, p.status, p.progress, p.updated_at,
			(SELECT count(*) FROM project_orders po JOIN orders o ON o.id = po.order_id
				WHERE po.project_id = p.id AND o.archived_at IS NULL)
		FROM projects p
		ORDER BY CASE p.status WHEN 'at_risk' THEN 0 WHEN 'delayed' THEN 1 ELSE 2 END, p.name, p.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Project, error) {
		var p models.Project
		err := row.Scan(&p.ID, &p.Name, &p.Partner, &p.Contract, &p.Stage, &p.Status, &p.Progress, &p.UpdatedAt, &p.Assignments)
		return p, err
	})
}
