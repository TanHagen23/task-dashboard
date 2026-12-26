package service

import (
	"strings"
	"testing"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

func TestListFilterOverdueUsesDushanbeToday(t *testing.T) {
	e := newEnv()
	// 21:00 UTC 16.12 — в Душанбе уже 17.12: срок 16.12 просрочен, срок 17.12 нет
	e.svc.clock = clock.Fixed(time.Date(2026, 12, 16, 21, 0, 0, 0, time.UTC))
	e.put(1, domain.StatusInProgress, 10, day(16))
	e.put(2, domain.StatusInProgress, 10, day(17))
	e.put(3, domain.StatusInReview, 10, day(16)) // на проверке со сроком в прошлом — в группе «На проверке», не «Просрочено»
	e.put(4, domain.StatusDone, 100, day(16))    // исполненное не просрочено никогда
	got, err := e.svc.All(ctx, chief, ListQuery{Status: StatusOverdue})
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, a := range got {
		ids = append(ids, a.ID)
	}
	if len(ids) != 1 || ids[0] != 1 {
		t.Errorf("просроченные: %v", ids)
	}
	got, err = e.svc.All(ctx, chief, ListQuery{Status: "in_review"})
	if err != nil || len(got) != 1 || got[0].ID != 3 {
		t.Errorf("на проверке: %v, %v", got, err)
	}
	got, err = e.svc.All(ctx, chief, ListQuery{Status: "in_progress"})
	if err != nil || len(got) != 1 || got[0].ID != 2 {
		t.Errorf("в работе в срок (просроченное в эту группу не входит): %v, %v", got, err)
	}
}

func TestListFilterValidation(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusNew, 0, day(20))
	for _, q := range []ListQuery{
		{Status: "late"},
		{AssigneeID: -1},
		{From: "завтра"},
		{From: "2026-12-20", To: "2026-12-19"},
	} {
		if _, err := e.svc.All(ctx, chief, q); err == nil {
			t.Errorf("фильтр %+v должен быть отклонён", q)
		}
	}
	// «с» равно «по» — один день, допустимо
	if got, err := e.svc.All(ctx, chief, ListQuery{From: "2026-12-20", To: "2026-12-20"}); err != nil || len(got) != 1 {
		t.Errorf("один день: %d, %v", len(got), err)
	}
	// слишком длинный поиск обрезается, а не роняет запрос
	if _, err := e.svc.All(ctx, chief, ListQuery{Query: strings.Repeat("я", 1000)}); err != nil {
		t.Errorf("длинный поиск: %v", err)
	}
	// не-исполнитель-пользователь с чужим фильтром: исполнителю общий список закрыт и с фильтром
	if _, err := e.svc.All(ctx, headA, ListQuery{Status: "new"}); err != models.ErrForbidden {
		t.Errorf("исполнитель в общем списке: %v", err)
	}
	if _, err := e.svc.Archived(ctx, headA, ListQuery{}); err != models.ErrForbidden {
		t.Errorf("исполнитель в архиве: %v", err)
	}
}
