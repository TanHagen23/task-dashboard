package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"taskdashboard/internal/clock"
)

type Result struct {
	Departments, Users, Assignments, Events int // сколько строк добавлено
	SkippedAssignments                      int // уже были в БД
}

// Run добавляет демо-данные. Только INSERT … ON CONFLICT DO NOTHING:
// существующие строки не меняются и не удаляются, повторный запуск безопасен.
// Чтобы получить свежие даты, заведите новую базу, а не стирайте старую.
func Run(ctx context.Context, pool *pgxpool.Pool, clk clock.Clock, password string) (Result, error) {
	var res Result
	if len(password) < 8 {
		return res, errors.New("SEED_PASSWORD: нужно минимум 8 символов")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return res, err
	}
	plan := Build(clk.Now())

	tx, err := pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	deptIDs := make([]int, len(plan.Departments))
	for i, name := range plan.Departments {
		tag, err := tx.Exec(ctx, `INSERT INTO departments (name) VALUES ($1) ON CONFLICT (name) DO NOTHING`, name)
		if err != nil {
			return res, fmt.Errorf("отдел %q: %w", name, err)
		}
		res.Departments += int(tag.RowsAffected())
		if err := tx.QueryRow(ctx, `SELECT id FROM departments WHERE name = $1`, name).Scan(&deptIDs[i]); err != nil {
			return res, err
		}
	}

	userIDs := map[string]int{}
	for _, u := range plan.Users {
		var dept *int
		if u.Dept >= 0 {
			dept = &deptIDs[u.Dept]
		}
		tag, err := tx.Exec(ctx, `INSERT INTO users (login, password_hash, full_name, role, department_id)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT (login) DO NOTHING`,
			u.Login, string(hash), u.FullName, u.Role, dept)
		if err != nil {
			return res, fmt.Errorf("пользователь %q: %w", u.Login, err)
		}
		res.Users += int(tag.RowsAffected())
		var id int
		if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE login = $1`, u.Login).Scan(&id); err != nil {
			return res, err
		}
		userIDs[u.Login] = id
	}

	chief, assistant := userIDs["chief"], userIDs["assistant"]
	headOf := map[int]int{} // индекс отдела → id начальника отдела
	for _, u := range plan.Users {
		if u.Role == "executor" {
			headOf[u.Dept] = userIDs[u.Login]
		}
	}

	for _, o := range plan.Assignments {
		assignee := headOf[o.Dept]
		created, updated := o.Events[0].At, o.Events[len(o.Events)-1].At
		var assignmentID int
		err := tx.QueryRow(ctx, `INSERT INTO orders
			(number, title, given_by, created_by, assignee_id, given_on, due_on, status, progress,
			 accepted_at, submitted_at, completed_at, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
			ON CONFLICT (number) DO NOTHING RETURNING id`,
			o.Number, o.Title, chief, assistant, assignee, o.GivenOn, o.DueOn, string(o.Status), o.Progress,
			o.AcceptedAt, o.SubmittedAt, o.CompletedAt, created, updated).Scan(&assignmentID)
		if errors.Is(err, pgx.ErrNoRows) {
			res.SkippedAssignments++ // поручение уже есть — журнал для него не дублируем
			continue
		}
		if err != nil {
			return res, fmt.Errorf("поручение %s: %w", o.Number, err)
		}
		res.Assignments++

		for _, s := range o.Submissions {
			if _, err := tx.Exec(ctx, `INSERT INTO order_submissions (order_id, note, submitted_by, created_at)
				VALUES ($1,$2,$3,$4)`, assignmentID, s.Note, assignee, s.At); err != nil {
				return res, fmt.Errorf("сдача %s: %w", o.Number, err)
			}
		}
		for _, e := range o.Events {
			actor := map[Actor]int{ActorChief: chief, ActorAssistant: assistant, ActorAssignee: assignee}[e.Actor]
			details, err := json.Marshal(e.Details)
			if err != nil {
				return res, err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO activity_log (entity_type, entity_id, actor_id, action, details, created_at)
				VALUES ('order',$1,$2,$3,$4,$5)`, assignmentID, actor, e.Action, details, e.At); err != nil {
				return res, fmt.Errorf("событие %s/%s: %w", o.Number, e.Action, err)
			}
			res.Events++
		}
	}
	return res, tx.Commit(ctx)
}
