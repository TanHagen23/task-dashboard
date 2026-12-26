package service

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

// StatusOverdue — значение фильтра «Просрочено». В базе такого статуса нет.
// Фильтр по статусу работает по тем же непересекающимся группам, что дашборд, метка в строке и «Отделы»
// (domain.BucketOf): новое и в работе — в срок, на проверке (даже со сроком в прошлом), исполнено, просрочено.
// Поэтому число на карточке дашборда равно числу строк в списке по ссылке с неё.
const StatusOverdue = string(domain.BucketOverdue)

// ListQuery — фильтр списков «Поручения», «Архив» и «Мои поручения» из адреса запроса, как его прислал клиент.
// Все условия работают вместе (И). Вкладки «Все» и «На проверке» — вид одного списка, их фронт получает из ответа.
type ListQuery struct {
	Query      string // номер и суть, без учёта регистра и «ё»
	Status     string // new | in_progress | in_review | done | overdue
	AssigneeID int    // ответственный (исполнитель)
	Department string // название отдела
	Project    string // название проекта
	From, To   string // срок поручения с … по …, ГГГГ-ММ-ДД, оба включительно
}

type listFilter struct {
	query      string
	status     string
	assigneeID int
	department string
	project    string
	from, to   *time.Time
}

const maxListQueryRunes = 100

// newListFilter проверяет фильтр. Неизвестный статус, дата не в формате ГГГГ-ММ-ДД и «с» позже «по» — отказ,
// а не пустой список: ошибка в адресе не должна выглядеть как «поручений нет». Неизвестный отдел, проект или
// ответственный отказа не дают: у них просто нет поручений (переход со страницы «Отделы» по названию).
func newListFilter(q ListQuery) (listFilter, error) {
	f := listFilter{
		status: q.Status, assigneeID: q.AssigneeID,
		department: strings.TrimSpace(q.Department), project: strings.TrimSpace(q.Project),
	}
	if f.status != "" && f.status != StatusOverdue && !domain.Status(f.status).Valid() {
		return f, models.ErrBadFilter
	}
	if f.assigneeID < 0 {
		return f, models.ErrBadFilter
	}
	if q.From != "" {
		d, err := parseDay(q.From)
		if err != nil {
			return f, err
		}
		f.from = &d
	}
	if q.To != "" {
		d, err := parseDay(q.To)
		if err != nil {
			return f, err
		}
		f.to = &d
	}
	if f.from != nil && f.to != nil && f.from.After(*f.to) {
		return f, models.ErrBadFilter
	}
	f.query = normalizeText(q.Query)
	if utf8.RuneCountInString(f.query) > maxListQueryRunes {
		f.query = string([]rune(f.query)[:maxListQueryRunes])
	}
	return f, nil
}

func normalizeText(s string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "ё", "е")
}

// match: поручение проходит, если подходит под каждое заданное условие.
func (f listFilter) match(a models.Assignment, today time.Time) bool {
	switch f.status {
	case "":
	default:
		if string(domain.BucketOf(a.Status, a.DueOn, today)) != f.status {
			return false
		}
	}
	if f.assigneeID != 0 && a.AssigneeID != f.assigneeID {
		return false
	}
	if f.department != "" && a.Department != f.department {
		return false
	}
	if f.project != "" && !strings.EqualFold(a.Project, f.project) {
		return false
	}
	if f.from != nil && a.DueOn.Before(*f.from) {
		return false
	}
	if f.to != nil && a.DueOn.After(*f.to) {
		return false
	}
	if f.query != "" && !strings.Contains(normalizeText(a.Number+" "+a.Title), f.query) {
		return false
	}
	return true
}

// narrow оставляет только подходящие поручения, порядок сохраняется.
func (f listFilter) narrow(list []models.Assignment, today time.Time) []models.Assignment {
	out := list[:0:0]
	for _, a := range list {
		if f.match(a, today) {
			out = append(out, a)
		}
	}
	return out
}

// Filters — справочники для фильтров списка: ответственные, отделы и проекты, из которых можно выбирать.
// Начальник Службы и помощник видят всех; исполнитель — только себя, свой отдел и проекты своих поручений.
func (s *AssignmentService) Filters(ctx context.Context, actor models.User) (models.ListFilters, error) {
	out := models.ListFilters{Assignees: []models.Person{}, Departments: []string{}, Projects: []string{}}
	if actor.Role == domain.RoleExecutor {
		out.Assignees = append(out.Assignees, models.Person{ID: actor.ID, FullName: actor.FullName, Department: actor.Department})
		if actor.Department != "" {
			out.Departments = append(out.Departments, actor.Department)
		}
		mine, err := s.repo.ByAssignee(ctx, actor.ID)
		if err != nil {
			return out, err
		}
		for _, a := range mine {
			if a.Project != "" && !slices.Contains(out.Projects, a.Project) {
				out.Projects = append(out.Projects, a.Project)
			}
		}
		slices.Sort(out.Projects)
		return out, nil
	}
	executors, err := s.repo.Executors(ctx)
	if err != nil {
		return out, err
	}
	out.Assignees = append(out.Assignees, executors...)
	departments, err := s.repo.Departments(ctx)
	if err != nil {
		return out, err
	}
	for _, d := range departments {
		out.Departments = append(out.Departments, d.Name)
	}
	projects, err := s.repo.Projects(ctx)
	if err != nil {
		return out, err
	}
	for _, p := range projects {
		out.Projects = append(out.Projects, p.Name)
	}
	slices.Sort(out.Projects)
	return out, nil
}
