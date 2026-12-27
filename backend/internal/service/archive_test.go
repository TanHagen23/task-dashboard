package service

import (
	"errors"
	"slices"
	"testing"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

func ids(list []models.AssignmentListItem) []int {
	var out []int
	for _, a := range list {
		out = append(out, a.ID)
	}
	return out
}

// Архив: только помощник, только «Исполнено»; архивное пропадает из списков и возвращается обратно.
func TestArchive(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusDone, 100, day(10))
	e.put(2, domain.StatusInReview, 50, day(20))

	for _, u := range []models.User{chief, headA, headB} {
		is(t, e.svc.Archive(ctx, u, 1), models.ErrForbidden)
		is(t, e.svc.Unarchive(ctx, u, 1), models.ErrForbidden)
	}
	is(t, e.svc.Archive(ctx, assistant, 2), models.ErrArchiveNotDone)
	is(t, e.svc.Unarchive(ctx, assistant, 1), models.ErrNotArchived)
	if err := e.svc.Archive(ctx, assistant, 99); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("нет поручения: %v", err)
	}
	if n := len(e.repo.Log); n != 0 {
		t.Fatalf("отказы оставили записи в журнале: %d", n)
	}

	if err := e.svc.Archive(ctx, assistant, 1); err != nil {
		t.Fatal(err)
	}
	// из основных списков пропало, в архиве есть
	if all, _ := e.svc.All(ctx, chief, ListQuery{}); !slices.Equal(ids(all), []int{2}) {
		t.Errorf("основной список: %v", ids(all))
	}
	if mine, _ := e.svc.Mine(ctx, headA, ListQuery{}); !slices.Equal(ids(mine), []int{2}) {
		t.Errorf("«Мои поручения»: %v", ids(mine))
	}
	archive, err := e.svc.Archived(ctx, assistant, ListQuery{})
	if err != nil || !slices.Equal(ids(archive), []int{1}) || archive[0].ArchivedAt == "" {
		t.Fatalf("архив: %+v %v", archive, err)
	}
	if !slices.Equal(archive[0].Allowed, []domain.Command{domain.CommandUnarchive}) {
		t.Errorf("помощнику в архиве доступно: %v", archive[0].Allowed)
	}
	if list, _ := e.svc.Archived(ctx, chief, ListQuery{}); len(list) != 1 || len(list[0].Allowed) != 0 {
		t.Errorf("начальнику в архиве: %+v", list)
	}
	_, err = e.svc.Archived(ctx, headA, ListQuery{})
	is(t, err, models.ErrForbidden)

	// карточка открывается по прямой ссылке, действий нет, кроме возврата у помощника
	d, err := e.svc.Detail(ctx, assistant, 1)
	if err != nil || d.ArchivedAt == "" || d.ArchivedBy != "user-2" || !slices.Equal(d.Allowed, []domain.Command{domain.CommandUnarchive}) {
		t.Errorf("карточка помощника: %+v %v", d, err)
	}
	for _, u := range []models.User{chief, headA} {
		if d, err := e.svc.Detail(ctx, u, 1); err != nil || len(d.Allowed) != 0 || d.ArchivedAt == "" {
			t.Errorf("карточка %s: %v %v", u.Role, d.Allowed, err)
		}
	}
	// с архивным ничего больше сделать нельзя
	is(t, e.svc.Archive(ctx, assistant, 1), models.ErrArchived)
	is(t, e.svc.Postpone(ctx, assistant, 1, "2026-12-30", "Перенос"), models.ErrArchived)

	if err := e.svc.Unarchive(ctx, assistant, 1); err != nil {
		t.Fatal(err)
	}
	if all, _ := e.svc.All(ctx, chief, ListQuery{}); !slices.Equal(ids(all), []int{1, 2}) {
		t.Errorf("после возврата: %v", ids(all))
	}
	if list, _ := e.svc.Archived(ctx, assistant, ListQuery{}); len(list) != 0 {
		t.Errorf("архив после возврата: %v", ids(list))
	}
	if all, _ := e.svc.All(ctx, assistant, ListQuery{}); !slices.Equal(all[0].Allowed, []domain.Command{domain.CommandArchive, domain.CommandProject}) {
		t.Errorf("после возврата снова можно в архив: %v", all[0].Allowed)
	}

	// журнал: оба события с помощником, статус и прогресс не тронуты
	ev := e.repo.Events(1)
	if got := e.repo.Actions(1); !slices.Equal(got, []string{domain.ActionAssignmentArchived, domain.ActionAssignmentUnarchived}) {
		t.Errorf("журнал: %v", got)
	}
	for _, x := range ev {
		if x.ActorID != assistant.ID {
			t.Errorf("в журнале не помощник: %+v", x)
		}
	}
	if a := e.repo.Items[1]; a.Status != domain.StatusDone || a.Progress != 100 || a.ArchivedAt != nil {
		t.Errorf("поручение после возврата: %+v", a)
	}
}

// Номер архивного поручения не выдаётся повторно: поручение остаётся в базе.
func TestArchiveKeepsNumbers(t *testing.T) {
	e := newEnv()
	in := CreateInput{Title: "[тест] Первое", AssigneeID: 3, GivenByID: 1, DueOn: "2026-12-30"}
	created, err := e.svc.Create(ctx, assistant, in)
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	a := e.repo.Items[id]
	e.put(id, domain.StatusDone, 100, a.DueOn)
	b := e.repo.Items[id]
	b.Number = a.Number
	e.repo.Put(b)
	if err := e.svc.Archive(ctx, assistant, id); err != nil {
		t.Fatal(err)
	}
	in.Title = "[тест] Второе"
	created2, err := e.svc.Create(ctx, assistant, in)
	if err != nil {
		t.Fatal(err)
	}
	id2 := created2.ID
	if first, second := e.repo.Items[id].Number, e.repo.Items[id2].Number; first != "ПР-2026-001" || second != "ПР-2026-002" {
		t.Errorf("номера: %s, %s", first, second)
	}
}
