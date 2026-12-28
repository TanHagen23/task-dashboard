package service

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type journalRepo interface {
	Activity(ctx context.Context, f models.ActivityFilter) ([]models.ActivityRow, error)
	CountActivity(ctx context.Context, f models.ActivityFilter) (int, error)
	Executors(ctx context.Context) ([]models.Person, error)
}

// JournalService — «Журнал действий»: только чтение, для начальника Службы и помощника.
type JournalService struct {
	repo  journalRepo
	clock clock.Clock
}

func NewJournalService(repo journalRepo, clk clock.Clock) *JournalService {
	return &JournalService{repo: repo, clock: clk}
}

// JournalPageSize — записей на странице журнала.
const JournalPageSize = 25

const maxQueryRunes = 100

// maxJournalPage — самая большая страница, которую принимает сервер. Больше — отказ 422 `bad_filter`: так огромное
// число в адресе не доходит до смещения в запросе (там оно переполнилось бы и дало бы ошибку базы).
const maxJournalPage = 100_000

// JournalQuery — фильтр из адреса запроса, как его прислал клиент.
type JournalQuery struct {
	Action     string
	AssigneeID int
	From, To   string // ГГГГ-ММ-ДД, оба включительно, по календарю Душанбе
	Query      string
	Page       int // с 1
}

// Page — страница журнала: новые записи сверху.
func (s *JournalService) Page(ctx context.Context, actor models.User, q JournalQuery) (models.ActivityPage, error) {
	if actor.Role != domain.RoleChief && actor.Role != domain.RoleAssistant {
		return models.ActivityPage{}, models.ErrForbidden
	}
	executors, err := s.repo.Executors(ctx)
	if err != nil {
		return models.ActivityPage{}, err
	}
	f, err := journalFilter(q, executors)
	if err != nil {
		return models.ActivityPage{}, err
	}
	if q.Page > maxJournalPage {
		return models.ActivityPage{}, models.ErrBadFilter
	}

	total, err := s.repo.CountActivity(ctx, f)
	if err != nil {
		return models.ActivityPage{}, err
	}
	// страница за последней (в адресе осталась от прежнего фильтра) сжимается до последней; пусто — первая
	lastPage := max((total+JournalPageSize-1)/JournalPageSize, 1)
	page := min(max(q.Page, 1), lastPage)
	f.Limit, f.Offset = JournalPageSize, (page-1)*JournalPageSize
	rows, err := s.repo.Activity(ctx, f)
	if err != nil {
		return models.ActivityPage{}, err
	}
	out := models.ActivityPage{
		Items: make([]models.ActivityView, 0, len(rows)), Total: total, Page: page, PageSize: JournalPageSize,
		Actions: domain.JournalActions, Executors: executors,
	}
	for _, r := range rows {
		if r.Details == nil {
			r.Details = map[string]any{}
		}
		out.Items = append(out.Items, models.ActivityView{
			ID: r.ID, At: stampTime(r.At), Actor: r.Actor, ActorRole: r.ActorRole, Action: r.Action, Details: r.Details,
			AssignmentID: r.AssignmentID, Number: r.Number, Title: r.Title, Archived: r.Archived,
			ProjectID: r.ProjectID, ProjectName: r.ProjectName, UserID: r.UserID, UserName: r.UserName,
		})
	}
	return out, nil
}

// journalFilter проверяет фильтр. Неизвестное действие или исполнитель — отказ, а не пустой список:
// так ошибка в адресе не выглядит как «событий не было».
func journalFilter(q JournalQuery, executors []models.Person) (models.ActivityFilter, error) {
	f := models.ActivityFilter{Action: q.Action, AssigneeID: q.AssigneeID}
	if f.Action != "" && !slices.Contains(domain.JournalActions, f.Action) {
		return f, models.ErrBadFilter
	}
	if f.AssigneeID != 0 && !hasPerson(executors, f.AssigneeID) {
		return f, models.ErrBadFilter
	}
	if q.From != "" {
		d, err := parseDay(q.From)
		if err != nil {
			return f, err
		}
		from := clock.At(d, 0)
		f.From = &from
	}
	if q.To != "" {
		d, err := parseDay(q.To)
		if err != nil {
			return f, err
		}
		until := clock.At(clock.AddDays(d, 1), 0) // «по» включительно: до начала следующего дня
		f.Until = &until
	}
	query := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(q.Query)), "ё", "е")
	if utf8.RuneCountInString(query) > maxQueryRunes {
		query = string([]rune(query)[:maxQueryRunes])
	}
	f.Query = query
	return f, nil
}
