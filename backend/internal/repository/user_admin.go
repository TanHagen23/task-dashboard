package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"taskdashboard/internal/models"
)

// Учётные записи для админ-панели. Хеш пароля читается только в user.go (вход) и пишется отсюда;
// наружу, в модели и журнал, он не попадает.

const selectUserRecord = `SELECT u.id, u.login, u.full_name, u.role, COALESCE(u.department_id, 0), COALESCE(d.name, ''),
		u.created_at, u.active, u.disabled_at
	FROM users u LEFT JOIN departments d ON d.id = u.department_id `

func scanUserRecord(row interface{ Scan(...any) error }) (models.UserRecord, error) {
	var u models.UserRecord
	err := row.Scan(&u.ID, &u.Login, &u.FullName, &u.Role, &u.DepartmentID, &u.Department, &u.CreatedAt, &u.Active, &u.DisabledAt)
	return u, err
}

// Users — все учётные записи, в том числе отключённые, по номеру.
func (r *UserRepository) Users(ctx context.Context) ([]models.UserRecord, error) {
	rows, err := r.pool.Query(ctx, selectUserRecord+`ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.UserRecord, error) { return scanUserRecord(row) })
}

func (r *UserRepository) UserRecordByID(ctx context.Context, id int) (models.UserRecord, error) {
	u, err := scanUserRecord(r.pool.QueryRow(ctx, selectUserRecord+`WHERE u.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return u, models.ErrNotFound
	}
	return u, err
}

// UserHistory — действия над пользователем от старых к новым (журнал, entity_type = 'user').
func (r *UserRepository) UserHistory(ctx context.Context, id int) ([]models.Event, error) {
	rows, err := r.pool.Query(ctx, `SELECT l.id, l.action, a.full_name, l.details, l.created_at
		FROM activity_log l JOIN users a ON a.id = l.actor_id
		WHERE l.entity_type = 'user' AND l.entity_id = $1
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

// Departments — отделы с их начальниками (для проверки «в отделе один начальник» и выпадающего списка).
func (r *UserRepository) Departments(ctx context.Context) ([]models.Department, error) {
	rows, err := r.pool.Query(ctx, `SELECT d.id, d.name, COALESCE(u.id, 0), COALESCE(u.full_name, '')
		FROM departments d LEFT JOIN users u ON u.department_id = d.id AND u.role = 'executor'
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

// CreateUser заводит пользователя и пишет «создан» в журнал одной транзакцией.
func (r *UserRepository) CreateUser(ctx context.Context, in models.NewUser) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var dept *int
	if in.DepartmentID != 0 {
		dept = &in.DepartmentID
	}
	var id int
	err = tx.QueryRow(ctx, `INSERT INTO users (login, password_hash, full_name, role, department_id, created_at)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		in.Login, in.PasswordHash, in.FullName, string(in.Role), dept, in.At).Scan(&id)
	if err != nil {
		return 0, userWriteError(err)
	}
	if err := insertEntityEvents(ctx, tx, "user", id, []models.NewEvent{in.Event}); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// ChangeUser правит пользователя одной транзакцией. Сначала блокируются все администраторы (по номеру, всегда в одном
// порядке), затем сама запись: два одновременных «отключить» или «сменить роль» выстраиваются в очередь, и второй
// видит уже новое число активных администраторов. decide решает, что записать, либо отказывает.
func (r *UserRepository) ChangeUser(ctx context.Context, id int, decide func(models.UserState) (models.UserChange, error)) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `SELECT id FROM users WHERE role = 'admin' ORDER BY id FOR UPDATE`); err != nil {
		return err
	}
	cur, err := scanUserRecord(tx.QueryRow(ctx, selectUserRecord+`WHERE u.id = $1 FOR UPDATE OF u`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrNotFound
	}
	if err != nil {
		return err
	}
	st := models.UserState{UserRecord: cur}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM orders WHERE assignee_id = $1 AND status <> 'done'`, id).Scan(&st.OpenAssignments); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'admin' AND active AND id <> $1`, id).Scan(&st.OtherActiveAdmins); err != nil {
		return err
	}
	ch, err := decide(st)
	if err != nil {
		return err
	}

	var role *string
	if ch.Role != nil {
		s := string(*ch.Role)
		role = &s
	}
	// отдел: nil — не менять, 0 — снять
	setDept, dept := ch.DepartmentID != nil, (*int)(nil)
	if setDept && *ch.DepartmentID != 0 {
		dept = ch.DepartmentID
	}
	setActive := ch.Active != nil
	active := setActive && *ch.Active
	if _, err := tx.Exec(ctx, `UPDATE users SET
			full_name     = COALESCE($2, full_name),
			role          = COALESCE($3, role),
			department_id = CASE WHEN $4 THEN $5 ELSE department_id END,
			password_hash = COALESCE($6, password_hash),
			active        = CASE WHEN $7 THEN $8 ELSE active END,
			disabled_at   = CASE WHEN $7 THEN CASE WHEN $8 THEN NULL ELSE $9::timestamptz END ELSE disabled_at END
		WHERE id = $1`,
		id, ch.FullName, role, setDept, dept, ch.PasswordHash, setActive, active, ch.At); err != nil {
		return userWriteError(err)
	}
	if err := insertEntityEvents(ctx, tx, "user", id, ch.Events); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// userWriteError: повтор логина и второй начальник в отделе — отказы по правилам, остальное — сбой.
func userWriteError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		switch pg.ConstraintName {
		case "users_login_key", "users_login_ci_key":
			return models.ErrUserLoginTaken
		case "users_one_head_per_department":
			return models.ErrUserDepartmentTaken
		}
	}
	return fmt.Errorf("пользователь: %w", err)
}
