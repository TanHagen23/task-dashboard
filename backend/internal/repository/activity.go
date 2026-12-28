package repository

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"taskdashboard/internal/models"
)

// «Журнал действий»: все записи activity_log, новые сверху. Это журнал событий, а не список поручений,
// поэтому записи об архивных поручениях в нём остаются (у строки пометка Archived).

// activityWhere — общий отбор для страницы и для подсчёта. Аргументы: $1 действие, $2 исполнитель,
// $3 с, $4 до, $5 шаблон поиска (уже строчными, «ё» → «е», спецсимволы LIKE экранированы).
const activityWhere = `
	FROM activity_log l
	JOIN users u ON u.id = l.actor_id
	LEFT JOIN orders o ON l.entity_type = 'order' AND o.id = l.entity_id
	LEFT JOIN projects pr ON l.entity_type = 'project' AND pr.id = l.entity_id
	LEFT JOIN users tu ON l.entity_type = 'user' AND tu.id = l.entity_id
	WHERE ($1 = '' OR l.action = $1)
	  AND ($2 = 0 OR o.assignee_id = $2)
	  AND ($3::timestamptz IS NULL OR l.created_at >= $3)
	  AND ($4::timestamptz IS NULL OR l.created_at < $4)
	  AND ($5 = '' OR translate(lower(concat_ws(' ', o.number, o.title, pr.name, tu.full_name, tu.login, u.full_name, l.details->>'reason', l.details->>'project',
		CASE WHEN l.action = 'order_project_changed' THEN concat_ws(' ', l.details->>'from', l.details->>'to') END)), 'ё', 'е') LIKE $5)`

func activityArgs(f models.ActivityFilter) []any {
	pattern := ""
	if f.Query != "" {
		pattern = "%" + likeEscaper.Replace(f.Query) + "%"
	}
	return []any{f.Action, f.AssigneeID, f.From, f.Until, pattern}
}

// в шаблоне LIKE «%» и «_» из ввода — обычные символы (экранирует «\», он в PostgreSQL по умолчанию)
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Activity — одна страница журнала по фильтру.
func (r *AssignmentRepository) Activity(ctx context.Context, f models.ActivityFilter) ([]models.ActivityRow, error) {
	args := append(activityArgs(f), f.Limit, f.Offset)
	rows, err := r.pool.Query(ctx, `SELECT l.id, l.created_at, u.full_name, u.role, l.action, l.details,
			COALESCE(o.id, 0), COALESCE(o.number, ''), COALESCE(o.title, ''), o.archived_at IS NOT NULL,
			COALESCE(pr.id, 0), COALESCE(pr.name, ''), COALESCE(tu.id, 0), COALESCE(tu.full_name, '')`+
		activityWhere+`
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $6 OFFSET $7`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.ActivityRow, error) {
		var a models.ActivityRow
		err := row.Scan(&a.ID, &a.At, &a.Actor, &a.ActorRole, &a.Action, &a.Details,
			&a.AssignmentID, &a.Number, &a.Title, &a.Archived, &a.ProjectID, &a.ProjectName, &a.UserID, &a.UserName)
		return a, err
	})
}

// CountActivity — сколько всего записей по фильтру (для постраничного вывода).
func (r *AssignmentRepository) CountActivity(ctx context.Context, f models.ActivityFilter) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `SELECT count(*)`+activityWhere, activityArgs(f)...).Scan(&n)
	return n, err
}
