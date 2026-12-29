package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"taskdashboard/internal/clock"
)

type Result struct {
	Departments, Users, Projects, Assignments, Events int // сколько строк добавлено
	// ProjectsFilled — проекты, заведённые до миграции 0004, у которых пустые новые поля (отдел, даты, описание):
	// сид заполняет только пустое, заполненное не трогает.
	ProjectsFilled int
	// ContractsFilled — проекты набора, у которых срок договора был пуст (до миграции 0007): он проставлен.
	ContractsFilled    int
	SkippedAssignments int // уже были в БД
	ExistingUsers      int // демо-пользователи, что уже были в БД: их пароль и роль сид не меняет
	// ForeignAssignments — в БД уже есть поручения, а демо-набора среди них нет. Такую базу сид не трогает:
	// поручения и проекты не добавляются (отделы и пользователи — как обычно), иначе данные перемешались бы.
	ForeignAssignments int
}

// Run добавляет демо-данные в новую пустую базу. Только INSERT … ON CONFLICT DO NOTHING:
// существующие строки не меняются и не удаляются, повторный запуск безопасен (по номеру поручения
// и названию проекта). Если в БД уже есть чужие поручения, а демо-набора нет, поручения и проекты
// не добавляются (см. Result.ForeignAssignments). Чтобы получить свежие даты, заведите новую базу.
func Run(ctx context.Context, pool *pgxpool.Pool, clk clock.Clock, password string) (Result, error) {
	var res Result
	if len(password) < 8 {
		return res, errors.New("SEED_PASSWORD: нужно минимум 8 символов")
	}
	if strings.HasPrefix(password, "CHANGE_ME") {
		return res, errors.New("SEED_PASSWORD: это пароль-заглушка из .env.example, задайте свой")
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
	res.ExistingUsers = len(plan.Users) - res.Users

	numbers := make([]string, len(plan.Assignments))
	for i, o := range plan.Assignments {
		numbers[i] = o.Number
	}
	var ours, foreign int
	if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE number = ANY($1)), count(*) FILTER (WHERE NOT number = ANY($1))
		FROM orders`, numbers).Scan(&ours, &foreign); err != nil {
		return res, err
	}
	if ours == 0 && foreign > 0 {
		res.ForeignAssignments = foreign
		return res, tx.Commit(ctx)
	}

	projectIDs := make([]int, len(plan.Projects))
	for i, p := range plan.Projects {
		tag, err := tx.Exec(ctx, `INSERT INTO projects
				(name, partner, contract, contract_until, stage, department_id, status, progress, start_on, end_on, description, created_at, updated_at)
			VALUES ($1,$2,$3,$13,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT (name) DO NOTHING`,
			p.Name, p.Partner, p.Contract, p.Stage, deptIDs[p.Dept], p.Status, p.Progress, p.StartOn, p.EndOn, p.Description,
			p.CreatedAt, p.UpdatedAt, p.ContractUntil)
		if err != nil {
			return res, fmt.Errorf("проект %q: %w", p.Name, err)
		}
		inserted := tag.RowsAffected() > 0
		res.Projects += int(tag.RowsAffected())
		if err := tx.QueryRow(ctx, `SELECT id FROM projects WHERE name = $1`, p.Name).Scan(&projectIDs[i]); err != nil {
			return res, err
		}
		filled := false
		if !inserted {
			// проект уже есть: если он из времён до 0004 и новые поля пусты, заполняем их; заполненное не трогаем
			tag, err := tx.Exec(ctx, `UPDATE projects SET department_id = $2, start_on = $3, end_on = $4, description = $5
				WHERE id = $1 AND department_id IS NULL AND start_on IS NULL AND end_on IS NULL AND description = ''`,
				projectIDs[i], deptIDs[p.Dept], p.StartOn, p.EndOn, p.Description)
			if err != nil {
				return res, fmt.Errorf("проект %q: %w", p.Name, err)
			}
			filled = tag.RowsAffected() > 0
			res.ProjectsFilled += int(tag.RowsAffected())
		}
		if !inserted {
			// проект из времён до 0007: срок договора пуст, заполняем; заполненное (и введённое помощником) не трогаем
			tag, err := tx.Exec(ctx, `UPDATE projects SET contract_until = $2 WHERE id = $1 AND contract_until IS NULL`,
				projectIDs[i], p.ContractUntil)
			if err != nil {
				return res, fmt.Errorf("проект %q: %w", p.Name, err)
			}
			res.ContractsFilled += int(tag.RowsAffected())
		}
		if inserted || filled {
			if err := insertProjectEvents(ctx, tx, projectIDs[i], p, userIDs["assistant"], &res); err != nil {
				return res, err
			}
		}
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
		var archivedBy *int
		if o.ArchivedAt != nil {
			archivedBy = &assistant
		}
		var assignmentID int
		err := tx.QueryRow(ctx, `INSERT INTO orders
			(number, title, given_by, created_by, assignee_id, given_on, due_on, status, progress,
			 accepted_at, submitted_at, completed_at, archived_at, archived_by, created_at, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
			ON CONFLICT (number) DO NOTHING RETURNING id`,
			o.Number, o.Title, chief, assistant, assignee, o.GivenOn, o.DueOn, string(o.Status), o.Progress,
			o.AcceptedAt, o.SubmittedAt, o.CompletedAt, o.ArchivedAt, archivedBy, created, updated).Scan(&assignmentID)
		if errors.Is(err, pgx.ErrNoRows) {
			res.SkippedAssignments++ // поручение уже есть — журнал для него не дублируем
			continue
		}
		if err != nil {
			return res, fmt.Errorf("поручение %s: %w", o.Number, err)
		}
		res.Assignments++
		if o.Project >= 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO project_orders (order_id, project_id) VALUES ($1,$2)
				ON CONFLICT (order_id) DO NOTHING`, assignmentID, projectIDs[o.Project]); err != nil {
				return res, fmt.Errorf("проект поручения %s: %w", o.Number, err)
			}
		}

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

// insertProjectEvents пишет историю проекта, если в журнале про него ещё ничего нет.
func insertProjectEvents(ctx context.Context, tx pgx.Tx, id int, p ProjectPlan, assistant int, res *Result) error {
	var has bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM activity_log WHERE entity_type = 'project' AND entity_id = $1)`, id).Scan(&has); err != nil {
		return err
	}
	if has {
		return nil
	}
	for _, e := range p.Events {
		details, err := json.Marshal(e.Details)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO activity_log (entity_type, entity_id, actor_id, action, details, created_at)
			VALUES ('project',$1,$2,$3,$4,$5)`, id, assistant, e.Action, details, e.At); err != nil {
			return fmt.Errorf("событие проекта %q: %w", p.Name, err)
		}
		res.Events++
	}
	return nil
}
