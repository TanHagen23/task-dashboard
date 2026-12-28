package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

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

// Поручения в БД лежат в таблице orders. Число переносов срока берётся из журнала,
// а начало текста сдачи — только у тех, что на проверке (начальнику видно доказательство прямо в списке).
// Архивные (archived_at задано) в списки и на дашборд не попадают: для них отдельный Archived.
const selectAssignment = `SELECT o.id, o.number, o.title, g.full_name, c.full_name, o.assignee_id, a.full_name, COALESCE(d.name, ''),
		o.given_on, o.due_on, o.status, o.progress, o.accepted_at, o.submitted_at, o.completed_at,
		(SELECT count(*) FROM activity_log l
			WHERE l.entity_type = 'order' AND l.entity_id = o.id AND l.action = 'order_deadline_changed'),
		COALESCE(CASE WHEN o.status = 'in_review'
			THEN (SELECT left(s.note, 400) FROM order_submissions s WHERE s.order_id = o.id ORDER BY s.id DESC LIMIT 1) END, ''),
		o.archived_at, COALESCE(ab.full_name, ''), COALESCE(p.name, ''), COALESCE(p.id, 0)
	FROM orders o
	JOIN users g ON g.id = o.given_by
	JOIN users c ON c.id = o.created_by
	JOIN users a ON a.id = o.assignee_id
	LEFT JOIN departments d ON d.id = a.department_id
	LEFT JOIN users ab ON ab.id = o.archived_by
	LEFT JOIN project_orders po ON po.order_id = o.id
	LEFT JOIN projects p ON p.id = po.project_id `

// Сначала неисполненные по возрастанию срока: просроченные оказываются наверху.
const orderAssignment = ` ORDER BY (o.status = 'done'), o.due_on, o.id`

func scanAssignment(row interface{ Scan(...any) error }) (models.Assignment, error) {
	var a models.Assignment
	err := row.Scan(&a.ID, &a.Number, &a.Title, &a.GivenBy, &a.CreatedBy, &a.AssigneeID, &a.Assignee, &a.Department,
		&a.GivenOn, &a.DueOn, &a.Status, &a.Progress, &a.AcceptedAt, &a.SubmittedAt, &a.CompletedAt,
		&a.DeadlineChanges, &a.Evidence, &a.ArchivedAt, &a.ArchivedBy, &a.Project, &a.ProjectID)
	return a, err
}

// All — все поручения, кроме архивных (списки и дашборд).
func (r *AssignmentRepository) All(ctx context.Context) ([]models.Assignment, error) {
	return r.list(ctx, selectAssignment+`WHERE o.archived_at IS NULL`+orderAssignment)
}

// ByAssignee — поручения исполнителя, кроме архивных.
func (r *AssignmentRepository) ByAssignee(ctx context.Context, userID int) ([]models.Assignment, error) {
	return r.list(ctx, selectAssignment+`WHERE o.assignee_id = $1 AND o.archived_at IS NULL`+orderAssignment, userID)
}

// Archived — архив, недавно перенесённые сверху.
func (r *AssignmentRepository) Archived(ctx context.Context) ([]models.Assignment, error) {
	return r.list(ctx, selectAssignment+`WHERE o.archived_at IS NOT NULL ORDER BY o.archived_at DESC, o.id`)
}

func (r *AssignmentRepository) list(ctx context.Context, sql string, args ...any) ([]models.Assignment, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Assignment, error) {
		return scanAssignment(row)
	})
}

func (r *AssignmentRepository) ByID(ctx context.Context, id int) (models.Assignment, error) {
	a, err := scanAssignment(r.pool.QueryRow(ctx, selectAssignment+`WHERE o.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return a, models.ErrNotFound
	}
	return a, err
}

func (r *AssignmentRepository) Submissions(ctx context.Context, id int) ([]models.Submission, error) {
	rows, err := r.pool.Query(ctx, selectSubmission+`WHERE s.order_id = $1 ORDER BY s.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Submission, error) { return scanSubmission(row) })
}

// Submission — одна сдача поручения id (нужна для скачивания файла).
func (r *AssignmentRepository) Submission(ctx context.Context, id, submissionID int) (models.Submission, error) {
	s, err := scanSubmission(r.pool.QueryRow(ctx, selectSubmission+`WHERE s.order_id = $1 AND s.id = $2`, id, submissionID))
	if errors.Is(err, pgx.ErrNoRows) {
		return s, models.ErrNotFound
	}
	return s, err
}

const selectSubmission = `SELECT s.id, s.note, COALESCE(s.file_name, ''), COALESCE(s.file_key, ''), COALESCE(s.file_size, 0),
		u.full_name, s.created_at
	FROM order_submissions s JOIN users u ON u.id = s.submitted_by `

func scanSubmission(row interface{ Scan(...any) error }) (models.Submission, error) {
	var s models.Submission
	err := row.Scan(&s.ID, &s.Note, &s.FileName, &s.FileKey, &s.FileSize, &s.SubmittedBy, &s.CreatedAt)
	return s, err
}

// History — журнал поручения от старых событий к новым.
func (r *AssignmentRepository) History(ctx context.Context, id int) ([]models.Event, error) {
	rows, err := r.pool.Query(ctx, `SELECT l.id, l.action, u.full_name, l.details, l.created_at
		FROM activity_log l JOIN users u ON u.id = l.actor_id
		WHERE l.entity_type = 'order' AND l.entity_id = $1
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

func (r *AssignmentRepository) Executors(ctx context.Context) ([]models.Person, error) {
	return r.people(ctx, `SELECT u.id, u.full_name, d.name, NOT u.active FROM users u JOIN departments d ON d.id = u.department_id
		WHERE u.role = 'executor' ORDER BY d.name`)
}

func (r *AssignmentRepository) Chiefs(ctx context.Context) ([]models.Person, error) {
	return r.people(ctx, `SELECT u.id, u.full_name, '', NOT u.active FROM users u WHERE u.role = 'chief' ORDER BY u.id`)
}

func (r *AssignmentRepository) people(ctx context.Context, sql string) ([]models.Person, error) {
	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Person, error) {
		var p models.Person
		err := row.Scan(&p.ID, &p.FullName, &p.Department, &p.Disabled)
		return p, err
	})
}

// Apply меняет поручение одной транзакцией. Строка блокируется, поэтому два одновременных
// действия не проскочат оба: второе увидит уже новый статус. decide получает текущее состояние
// и решает, что записать, либо отказывает; при отказе в БД ничего не меняется.
func (r *AssignmentRepository) Apply(ctx context.Context, id int, decide func(models.Assignment) (models.Change, error)) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	cur, err := scanAssignment(tx.QueryRow(ctx, selectAssignment+`WHERE o.id = $1 FOR UPDATE OF o`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNotFound
	}
	if err != nil {
		return err
	}
	ch, err := decide(cur)
	if err != nil {
		return err
	}

	var status *string
	if ch.Status != nil {
		s := string(*ch.Status)
		status = &s
	}
	if _, err := tx.Exec(ctx, `UPDATE orders SET
			status = COALESCE($2, status), progress = COALESCE($3, progress), due_on = COALESCE($4, due_on),
			accepted_at = COALESCE($5, accepted_at), submitted_at = COALESCE($6, submitted_at),
			completed_at = COALESCE($7, completed_at), updated_at = $8,
			archived_at = CASE WHEN $9 THEN NULL ELSE COALESCE($10, archived_at) END,
			archived_by = CASE WHEN $9 THEN NULL ELSE COALESCE($11, archived_by) END
		WHERE id = $1`,
		id, status, ch.Progress, ch.DueOn, ch.AcceptedAt, ch.SubmittedAt, ch.CompletedAt, ch.At,
		ch.Unarchive, ch.ArchivedAt, ch.ArchivedBy); err != nil {
		return fmt.Errorf("обновление поручения %d: %w", id, err)
	}
	if ch.SetProject {
		if err := setProjectLink(ctx, tx, id, ch.ProjectID); err != nil {
			return err
		}
	}
	if s := ch.Submission; s != nil {
		var name, key *string
		var size *int64
		if s.File != nil {
			name, key, size = &s.File.Name, &s.File.Key, &s.File.Size
		}
		if _, err := tx.Exec(ctx, `INSERT INTO order_submissions (order_id, note, file_name, file_key, file_size, submitted_by, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, id, s.Note, name, key, size, s.SubmittedBy, s.At); err != nil {
			return fmt.Errorf("сдача поручения %d: %w", id, err)
		}
	}
	if err := insertEvents(ctx, tx, id, ch.Events); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Create заводит поручение и присваивает номер ПР-<год>-<порядковый>. Номера выдаются под
// блокировкой транзакции, поэтому два помощника не получат один номер. Архивные считаются тоже:
// поручения не удаляются, и номер не выдаётся повторно.
func (r *AssignmentRepository) Create(ctx context.Context, year int, in models.NewAssignment) (models.CreatedAssignment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.CreatedAssignment{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('orders.number'))`); err != nil {
		return models.CreatedAssignment{}, err
	}
	prefix := fmt.Sprintf("ПР-%d-", year)
	var next int
	if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(substring(number from '(\d+)$')::int), 0) + 1
		FROM orders WHERE number LIKE $1`, prefix+"%").Scan(&next); err != nil {
		return models.CreatedAssignment{}, err
	}
	number := fmt.Sprintf("%s%03d", prefix, next)
	var id int
	if err := tx.QueryRow(ctx, `INSERT INTO orders (number, title, given_by, created_by, assignee_id, given_on, due_on, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8) RETURNING id`,
		number, in.Title, in.GivenByID, in.CreatedBy, in.AssigneeID, in.GivenOn, in.DueOn, in.At).Scan(&id); err != nil {
		return models.CreatedAssignment{}, fmt.Errorf("новое поручение: %w", err)
	}
	if in.ProjectID != nil {
		if err := setProjectLink(ctx, tx, id, in.ProjectID); err != nil {
			return models.CreatedAssignment{}, err
		}
	}
	if err := insertEvents(ctx, tx, id, in.Events); err != nil {
		return models.CreatedAssignment{}, err
	}
	return models.CreatedAssignment{ID: id, Number: number}, tx.Commit(ctx)
}

// setProjectLink привязывает поручение к проекту (или меняет проект). projectID nil — снимает привязку:
// удаляется только строка связи, само поручение и проект остаются, а что было, видно в журнале.
func setProjectLink(ctx context.Context, tx pgx.Tx, id int, projectID *int) error {
	if projectID == nil {
		if _, err := tx.Exec(ctx, `DELETE FROM project_orders WHERE order_id = $1`, id); err != nil {
			return fmt.Errorf("снятие проекта у поручения %d: %w", id, err)
		}
		return nil
	}
	if _, err := tx.Exec(ctx, `INSERT INTO project_orders (order_id, project_id) VALUES ($1, $2)
		ON CONFLICT (order_id) DO UPDATE SET project_id = EXCLUDED.project_id`, id, *projectID); err != nil {
		return fmt.Errorf("проект поручения %d: %w", id, err)
	}
	return nil
}

func insertEvents(ctx context.Context, tx pgx.Tx, id int, events []models.NewEvent) error {
	return insertEntityEvents(ctx, tx, "order", id, events)
}

// insertEntityEvents пишет события журнала о записи: поручении ('order') или проекте ('project').
func insertEntityEvents(ctx context.Context, tx pgx.Tx, entityType string, id int, events []models.NewEvent) error {
	for _, e := range events {
		details := e.Details
		if details == nil {
			details = map[string]any{}
		}
		raw, err := json.Marshal(details)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO activity_log (entity_type, entity_id, actor_id, action, details, created_at)
			VALUES ($1,$2,$3,$4,$5,$6)`, entityType, id, e.ActorID, e.Action, raw, e.At); err != nil {
			return fmt.Errorf("журнал %s: %w", e.Action, err)
		}
	}
	return nil
}
