package service

import (
	"cmp"
	"context"
	"slices"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

type notificationRepo interface {
	All(ctx context.Context) ([]models.Assignment, error) // без архивных
	ByAssignee(ctx context.Context, userID int) ([]models.Assignment, error)
	History(ctx context.Context, id int) ([]models.Event, error)
}

// NotificationService — колокольчик в шапке: что требует внимания этой роли. Считается заново
// на каждый запрос по текущим поручениям, ничего не хранит. Архивные не попадают (их нет в All и ByAssignee).
type NotificationService struct {
	repo  notificationRepo
	clock clock.Clock
}

func NewNotificationService(repo notificationRepo, clk clock.Clock) *NotificationService {
	return &NotificationService{repo: repo, clock: clk}
}

// Порядок групп в списке для каждой роли.
var notificationOrder = map[domain.Role][]models.NotificationKind{
	domain.RoleChief:     {models.NotifyInReview, models.NotifyOverdue},
	domain.RoleAssistant: {models.NotifyOverdue, models.NotifyDueSoon},
	domain.RoleExecutor:  {models.NotifyReturned, models.NotifyNew, models.NotifyOverdue, models.NotifyDueSoon},
}

// For — уведомления пользователя. Каждое поручение попадает не больше чем в одну группу.
//   - Начальник Службы: на проверке (ждут его решения), просроченные (кроме тех, что на проверке).
//   - Помощник: просроченные, срок через 1–3 дня.
//   - Исполнитель (только свои): возвращённые на доработку, новые, просроченные и срок сегодня или
//     через 1–3 дня; кроме тех, что сейчас на проверке: там ход за начальником.
func (s *NotificationService) For(ctx context.Context, actor models.User) (models.Notifications, error) {
	var list []models.Assignment
	var err error
	if actor.Role == domain.RoleExecutor {
		list, err = s.repo.ByAssignee(ctx, actor.ID)
	} else {
		list, err = s.repo.All(ctx)
	}
	if err != nil {
		return models.Notifications{}, err
	}
	today := clock.Today(s.clock)
	out := models.Notifications{Items: []models.Notification{}}
	for _, a := range list {
		kind, ok := notificationKind(actor.Role, a, today)
		if !ok {
			continue
		}
		n := models.Notification{
			Kind: kind, ID: a.ID, Number: a.Number, Title: a.Title, Department: a.Department,
			DueOn: a.DueOn.Format(time.DateOnly),
		}
		if d, ok := domain.DeadlineOf(a.Status, a.DueOn, today); ok {
			n.Deadline = &d
		}
		if actor.Role == domain.RoleExecutor && a.Status == domain.StatusInProgress {
			reason, returned, err := s.returnReason(ctx, a.ID)
			if err != nil {
				return models.Notifications{}, err
			}
			if returned {
				n.Kind, n.Reason = models.NotifyReturned, reason
			}
		}
		if n.Kind == "" {
			continue // в работе, не возвращено и срок не близко
		}
		out.Items = append(out.Items, n)
	}
	order := notificationOrder[actor.Role]
	byDue := map[int]time.Time{}
	for _, a := range list {
		byDue[a.ID] = a.DueOn
	}
	slices.SortStableFunc(out.Items, func(x, y models.Notification) int {
		return cmp.Or(
			cmp.Compare(slices.Index(order, x.Kind), slices.Index(order, y.Kind)),
			byDue[x.ID].Compare(byDue[y.ID]),
			cmp.Compare(x.ID, y.ID),
		)
	})
	out.Count = len(out.Items)
	return out, nil
}

// notificationKind — группа поручения по сроку и статусу. «Возвращено» уточняет For по журналу.
func notificationKind(role domain.Role, a models.Assignment, today time.Time) (models.NotificationKind, bool) {
	d, hasDeadline := domain.DeadlineOf(a.Status, a.DueOn, today)
	overdue := hasDeadline && d.Kind == domain.DeadlineOverdue
	switch role {
	case domain.RoleChief:
		switch {
		case a.Status == domain.StatusInReview:
			return models.NotifyInReview, true
		case overdue:
			return models.NotifyOverdue, true
		}
	case domain.RoleAssistant:
		switch {
		case overdue:
			return models.NotifyOverdue, true
		case hasDeadline: // сегодня или через 1–3 дня (просрочку отсёк первый case)
			return models.NotifyDueSoon, true
		}
	case domain.RoleExecutor:
		switch {
		case a.Status == domain.StatusInReview || a.Status == domain.StatusDone:
			return "", false
		case a.Status == domain.StatusNew:
			return models.NotifyNew, true
		case overdue:
			return models.NotifyOverdue, true
		case hasDeadline: // сегодня или через 1–3 дня
			return models.NotifyDueSoon, true
		case a.Status == domain.StatusInProgress:
			// может оказаться возвращённым: For проверит журнал и отбросит, если нет
			return "", true
		}
	}
	return "", false
}

// returnReason: последнее из «сдано» и «возвращено» в журнале — возврат? Тогда поручение
// вернули на доработку и исполнитель его ещё не сдал снова.
func (s *NotificationService) returnReason(ctx context.Context, id int) (string, bool, error) {
	history, err := s.repo.History(ctx, id)
	if err != nil {
		return "", false, err
	}
	for i := len(history) - 1; i >= 0; i-- {
		switch history[i].Action {
		case domain.ActionAssignmentReturned:
			reason, _ := history[i].Details["reason"].(string)
			return reason, true, nil
		case domain.ActionAssignmentSubmitted:
			return "", false, nil
		}
	}
	return "", false, nil
}
