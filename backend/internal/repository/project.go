package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"taskdashboard/internal/models"
)

// Поручения проекта считаются без архивных (как на дашборде и в списках).
// Ответственный — начальник отдела проекта (исполнитель отдела); «последнее обновление» — дата последней записи
// о проекте в журнале (создан, изменён), а при её отсутствии p.updated_at.
const selectProject = `SELECT p.id, p.name, p.partner, p.contract, p.contract_until, p.stage, COALESCE(p.department_id, 0), COALESCE(d.name, ''),
		COALESCE((SELECT h.full_name FROM users h WHERE h.department_id = p.department_id AND h.role = 'executor'
			ORDER BY h.id LIMIT 1), ''),
		p.status, p.progress, p.start_on, p.end_on, p.description, p.created_at,
		COALESCE((SELECT max(l.created_at) FROM activity_log l WHERE l.entity_type = 'project' AND l.entity_id = p.id), p.updated_at),
		(SELECT count(*) FROM project_orders po JOIN orders o ON o.id = po.order_id
			WHERE po.project_id = p.id AND o.archived_at IS NULL)
	FROM projects p
	LEFT JOIN departments d ON d.id = p.department_id `

func scanProject(row interface{ Scan(...any) error }) (models.Project, error) {
	var p models.Project
	err := row.Scan(&p.ID, &p.Name, &p.Partner, &p.Contract, &p.ContractUntil, &p.Stage, &p.DepartmentID, &p.Department, &p.Head,
		&p.Status, &p.Progress, &p.StartOn, &p.EndOn, &p.Description, &p.CreatedAt, &p.UpdatedAt, &p.Assignments)
	return p, err
}

// Projects — все проекты: сначала те, где что-то не так (риск, задержка), затем по названию; завершённые в конце.
func (r *AssignmentRepository) Projects(ctx context.Context) ([]models.Project, error) {
	rows, err := r.pool.Query(ctx, selectProject+`ORDER BY
		CASE p.status WHEN 'at_risk' THEN 0 WHEN 'delayed' THEN 1 WHEN 'completed' THEN 3 ELSE 2 END, p.name, p.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Project, error) { return scanProject(row) })
}

func (r *AssignmentRepository) ProjectByID(ctx context.Context, id int) (models.Project, error) {
	p, err := scanProject(r.pool.QueryRow(ctx, selectProject+`WHERE p.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return p, models.ErrNotFound
	}
	return p, err
}

// ProjectAssignments — неархивные поручения проекта, в порядке списков (просроченные выше).
func (r *AssignmentRepository) ProjectAssignments(ctx context.Context, id int) ([]models.Assignment, error) {
	return r.list(ctx, selectAssignment+`WHERE po.project_id = $1 AND o.archived_at IS NULL`+orderAssignment, id)
}

// ProjectHistory — изменения проекта от старых к новым (журнал, entity_type = 'project').
func (r *AssignmentRepository) ProjectHistory(ctx context.Context, id int) ([]models.Event, error) {
	rows, err := r.pool.Query(ctx, `SELECT l.id, l.action, u.full_name, l.details, l.created_at
		FROM activity_log l JOIN users u ON u.id = l.actor_id
		WHERE l.entity_type = 'project' AND l.entity_id = $1
		ORDER BY l.created_at, l.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Event, error) {
		var e models.Event
		err := row.Scan(&e.ID, &e.Action, &e.Actor, &e.Details, &e.At)
		return e, err
	})
}

// CreateProject заводит проект и пишет «создан» в журнал одной транзакцией.
func (r *AssignmentRepository) CreateProject(ctx context.Context, in models.NewProject) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var id int
	err = tx.QueryRow(ctx, `INSERT INTO projects
			(name, partner, contract, contract_until, stage, department_id, status, progress, start_on, end_on, description, created_at, updated_at)
		VALUES ($1,$2,$3,$12,$4,$5,$6,$7,$8,$9,$10,$11,$11) RETURNING id`,
		in.Name, in.Partner, in.Contract, in.Stage, in.DepartmentID, in.Status, in.Progress, in.StartOn, in.EndOn, in.Description, in.At, in.ContractUntil).Scan(&id)
	if err != nil {
		return 0, projectWriteError(err)
	}
	if err := insertEntityEvents(ctx, tx, "project", id, []models.NewEvent{in.Event}); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// UpdateProject правит проект одной транзакцией: строка блокируется, decide видит текущие значения
// и либо возвращает новые поля вместе с записью истории, либо отказывает (в БД ничего не меняется).
func (r *AssignmentRepository) UpdateProject(ctx context.Context, id int, decide func(models.Project) (models.ProjectUpdate, error)) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	cur, err := scanProject(tx.QueryRow(ctx, selectProject+`WHERE p.id = $1 FOR UPDATE OF p`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNotFound
	}
	if err != nil {
		return err
	}
	up, err := decide(cur)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE projects SET name=$2, partner=$3, contract=$4, stage=$5, department_id=$6, status=$7,
			progress=$8, start_on=$9, end_on=$10, description=$11, updated_at=$12, contract_until=$13 WHERE id=$1`,
		id, up.Name, up.Partner, up.Contract, up.Stage, up.DepartmentID, up.Status, up.Progress, up.StartOn, up.EndOn,
		up.Description, up.At, up.ContractUntil); err != nil {
		return projectWriteError(err)
	}
	if err := insertEntityEvents(ctx, tx, "project", id, up.Events); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// projectWriteError: повтор названия — отказ по правилам, остальное — сбой.
func projectWriteError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" && (pg.ConstraintName == "projects_name_key" || pg.ConstraintName == "projects_name_ci_key") {
		return models.ErrProjectNameTaken
	}
	return fmt.Errorf("проект: %w", err)
}
