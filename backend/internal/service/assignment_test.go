package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
	"taskdashboard/internal/testsupport"
)

var ctx = context.Background()

// 10:00 UTC 17.12.2026 — в Душанбе 15:00 того же дня
var testNow = time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

func day(d int) time.Time { return testsupport.Day(2026, 12, d) }

var (
	chief     = models.User{ID: 1, FullName: "Начальник", Role: domain.RoleChief}
	assistant = models.User{ID: 2, FullName: "Помощник", Role: domain.RoleAssistant}
	headA     = models.User{ID: 3, FullName: "Исполнитель А", Role: domain.RoleExecutor}
	headB     = models.User{ID: 4, FullName: "Исполнитель Б", Role: domain.RoleExecutor}
)

type env struct {
	svc   *AssignmentService
	repo  *testsupport.MemRepo
	files *testsupport.MemFiles
}

func newEnv() env {
	repo := testsupport.NewMemRepo()
	repo.ExecutorsOf = []models.Person{{ID: 3, FullName: "Исполнитель А", Department: "Отдел А"}, {ID: 4, FullName: "Исполнитель Б", Department: "Отдел Б"}}
	repo.ChiefsOf = []models.Person{{ID: 1, FullName: "Начальник"}}
	files := testsupport.NewMemFiles()
	return env{svc: NewAssignmentService(repo, files, clock.Fixed(testNow)), repo: repo, files: files}
}

// put кладёт поручение исполнителя А в нужном статусе так, как его хранит БД.
func (e env) put(id int, status domain.Status, progress int, due time.Time) models.Assignment {
	at := testNow.Add(-24 * time.Hour)
	a := models.Assignment{ID: id, Number: "ДМ-001", Title: "Проверка", AssigneeID: headA.ID, GivenOn: day(1), DueOn: due, Status: status, Progress: progress}
	if status != domain.StatusNew {
		a.AcceptedAt = &at
	}
	if status == domain.StatusInReview || status == domain.StatusDone {
		a.SubmittedAt = &at
	}
	if status == domain.StatusDone {
		a.CompletedAt = &at
		a.Progress = 100
	}
	return e.repo.Put(a)
}

func is(t *testing.T, err error, want *models.RuleError) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("ошибка %v, ожидалась %q", err, want.Code)
	}
}

func TestAssignmentViews(t *testing.T) {
	// 21:00 UTC 16.12 — в Душанбе уже 17.12, поэтому срок 16.12 просрочен
	e := newEnv()
	e.svc.clock = clock.Fixed(time.Date(2026, 12, 16, 21, 0, 0, 0, time.UTC))
	e.put(1, domain.StatusInProgress, 10, day(16))
	e.put(2, domain.StatusInReview, 10, day(16))

	got, err := e.svc.All(ctx, chief, ListQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if !got[0].Overdue || got[0].Bucket != domain.BucketOverdue || got[0].DueOn != "2026-12-16" {
		t.Errorf("в работе с прошедшим сроком: %+v", got[0])
	}
	if !got[1].Overdue || got[1].Bucket != domain.BucketInReview {
		t.Errorf("на проверке с прошедшим сроком: %+v", got[1])
	}
	empty, err := e.svc.Mine(ctx, models.User{ID: 7, Role: domain.RoleExecutor}, ListQuery{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("пустой список должен быть [] (не nil): %#v, %v", empty, err)
	}
}

func TestCreate(t *testing.T) {
	e := newEnv()
	in := CreateInput{Title: "  Проверить реле  ", AssigneeID: 3, GivenByID: 1, DueOn: "2026-12-30"}

	created, err := e.svc.Create(ctx, assistant, in)
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	if created.Number != "ПР-2026-001" {
		t.Errorf("номер в результате Create: %q", created.Number)
	}
	a, _ := e.repo.ByID(ctx, id)
	if a.Number != "ПР-2026-001" || a.Status != domain.StatusNew || a.Progress != 0 || a.Title != "Проверить реле" {
		t.Errorf("создано: %+v", a)
	}
	if !a.GivenOn.Equal(day(17)) || !a.DueOn.Equal(day(30)) || a.AssigneeID != 3 {
		t.Errorf("даты или исполнитель: %+v", a)
	}
	events := e.repo.Events(id)
	if len(events) != 1 || events[0].Action != domain.ActionAssignmentCreated || events[0].ActorID != assistant.ID {
		t.Errorf("журнал: %+v", events)
	}

	created2, _ := e.svc.Create(ctx, assistant, in)
	id2 := created2.ID
	if a2, _ := e.repo.ByID(ctx, id2); a2.Number != "ПР-2026-002" {
		t.Errorf("второй номер: %s", a2.Number)
	}

	// срок «сегодня» допустим
	in.DueOn = "2026-12-17"
	if _, err := e.svc.Create(ctx, assistant, in); err != nil {
		t.Errorf("срок сегодня: %v", err)
	}
}

func TestCreateRejects(t *testing.T) {
	good := CreateInput{Title: "Суть", AssigneeID: 3, GivenByID: 1, DueOn: "2026-12-30"}
	cases := []struct {
		name   string
		actor  models.User
		mutate func(*CreateInput)
		want   *models.RuleError
	}{
		{"начальник не создаёт", chief, nil, models.ErrForbidden},
		{"исполнитель не создаёт", headA, nil, models.ErrForbidden},
		{"пустая суть", assistant, func(in *CreateInput) { in.Title = " \t " }, models.ErrTitleRequired},
		{"слишком длинная суть", assistant, func(in *CreateInput) { in.Title = strings.Repeat("я", 301) }, models.ErrTitleTooLong},
		{"неверная дата", assistant, func(in *CreateInput) { in.DueOn = "30.12.2026" }, models.ErrBadDate},
		{"пустая дата", assistant, func(in *CreateInput) { in.DueOn = "" }, models.ErrBadDate},
		{"срок вчера", assistant, func(in *CreateInput) { in.DueOn = "2026-12-16" }, models.ErrDueInPast},
		{"исполнитель не из списка", assistant, func(in *CreateInput) { in.AssigneeID = 2 }, models.ErrAssigneeInvalid},
		{"исполнителя нет", assistant, func(in *CreateInput) { in.AssigneeID = 0 }, models.ErrAssigneeInvalid},
		{"кто дал — не начальник", assistant, func(in *CreateInput) { in.GivenByID = 3 }, models.ErrGivenByInvalid},
	}
	for _, c := range cases {
		e := newEnv()
		in := good
		if c.mutate != nil {
			c.mutate(&in)
		}
		_, err := e.svc.Create(ctx, c.actor, in)
		t.Run(c.name, func(t *testing.T) { is(t, err, c.want) })
		if len(e.repo.Items) != 0 {
			t.Errorf("%s: поручение всё же создано", c.name)
		}
	}
}

func TestAccept(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusNew, 0, day(20))

	is(t, e.svc.Accept(ctx, chief, 1), models.ErrForbidden)
	is(t, e.svc.Accept(ctx, assistant, 1), models.ErrForbidden)
	if err := e.svc.Accept(ctx, headB, 1); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("чужое поручение: %v", err)
	}
	if got, _ := e.repo.ByID(ctx, 1); got.Status != domain.StatusNew {
		t.Fatal("отказы изменили поручение")
	}

	if err := e.svc.Accept(ctx, headA, 1); err != nil {
		t.Fatal(err)
	}
	a, _ := e.repo.ByID(ctx, 1)
	if a.Status != domain.StatusInProgress || a.AcceptedAt == nil || !a.AcceptedAt.Equal(testNow) || a.Progress != 0 {
		t.Errorf("после «Принято»: %+v", a)
	}
	if got := e.repo.Actions(1); len(got) != 1 || got[0] != domain.ActionAssignmentAccepted {
		t.Errorf("журнал: %v", got)
	}
	is(t, e.svc.Accept(ctx, headA, 1), models.ErrInvalidTransition) // повторно нельзя
	if err := e.svc.Accept(ctx, headA, 999); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("несуществующее поручение: %v", err)
	}
}

func TestSetProgress(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusNew, 0, day(20))
	e.put(2, domain.StatusInProgress, 30, day(20))
	e.put(3, domain.StatusInReview, 90, day(20))
	e.put(4, domain.StatusDone, 100, day(20))

	is(t, e.svc.SetProgress(ctx, headA, 1, 10), models.ErrAcceptFirst) // до «Принято» нельзя
	is(t, e.svc.SetProgress(ctx, headA, 3, 95), models.ErrInvalidTransition)
	is(t, e.svc.SetProgress(ctx, headA, 4, 50), models.ErrInvalidTransition)
	is(t, e.svc.SetProgress(ctx, chief, 2, 50), models.ErrForbidden)
	is(t, e.svc.SetProgress(ctx, assistant, 2, 50), models.ErrForbidden)
	if err := e.svc.SetProgress(ctx, headB, 2, 50); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("чужое поручение: %v", err)
	}
	is(t, e.svc.SetProgress(ctx, headA, 2, 100), models.ErrProgressRange) // 100% ставит только начальник
	is(t, e.svc.SetProgress(ctx, headA, 2, -1), models.ErrProgressRange)
	is(t, e.svc.SetProgress(ctx, headA, 2, 30), models.ErrProgressUnchanged)

	if err := e.svc.SetProgress(ctx, headA, 2, 99); err != nil {
		t.Fatal(err)
	}
	if a, _ := e.repo.ByID(ctx, 2); a.Progress != 99 || a.Status != domain.StatusInProgress {
		t.Errorf("после: %+v", a)
	}
	ev := e.repo.Events(2)
	if len(ev) != 1 || ev[0].Action != domain.ActionAssignmentProgressChanged || ev[0].Details["from"] != 30 || ev[0].Details["to"] != 99 {
		t.Errorf("журнал: %+v", ev)
	}
	// прогресс можно и уменьшить (поправить ошибку)
	if err := e.svc.SetProgress(ctx, headA, 2, 0); err != nil {
		t.Errorf("уменьшение: %v", err)
	}
}

func TestSubmit(t *testing.T) {
	t.Run("из «В работе»", func(t *testing.T) {
		e := newEnv()
		e.put(1, domain.StatusInProgress, 60, day(20))
		if err := e.svc.Submit(ctx, headA, 1, SubmitInput{Note: "  Готово, акт приложен.  "}); err != nil {
			t.Fatal(err)
		}
		a, _ := e.repo.ByID(ctx, 1)
		if a.Status != domain.StatusInReview || a.Progress != 60 || a.SubmittedAt == nil {
			t.Errorf("после сдачи: %+v", a)
		}
		subs, _ := e.repo.Submissions(ctx, 1)
		if len(subs) != 1 || subs[0].Note != "Готово, акт приложен." || subs[0].FileKey != "" {
			t.Errorf("сдача: %+v", subs)
		}
		if got := e.repo.Actions(1); len(got) != 1 || got[0] != domain.ActionAssignmentSubmitted {
			t.Errorf("журнал: %v", got)
		}
	})

	t.Run("из «Новое»: принятие подразумевается и попадает в журнал", func(t *testing.T) {
		e := newEnv()
		e.put(1, domain.StatusNew, 0, day(20))
		if err := e.svc.Submit(ctx, headA, 1, SubmitInput{Note: "Было сделано заранее"}); err != nil {
			t.Fatal(err)
		}
		a, _ := e.repo.ByID(ctx, 1)
		if a.Status != domain.StatusInReview || a.AcceptedAt == nil {
			t.Errorf("после сдачи нового: %+v", a)
		}
		got := e.repo.Actions(1)
		if len(got) != 2 || got[0] != domain.ActionAssignmentAccepted || got[1] != domain.ActionAssignmentSubmitted {
			t.Errorf("журнал: %v", got)
		}
		if e.repo.Events(1)[0].Details["implicit"] != true {
			t.Error("неявное принятие должно быть помечено")
		}
	})

	t.Run("с файлом", func(t *testing.T) {
		e := newEnv()
		e.put(1, domain.StatusInProgress, 60, day(20))
		file := &Upload{Name: `C:\Users\boss\Документы\Акт приёмки.PDF`, Body: strings.NewReader("%PDF-1.7 pdf-данные")}
		if err := e.svc.Submit(ctx, headA, 1, SubmitInput{Note: "Акт во вложении", File: file}); err != nil {
			t.Fatal(err)
		}
		subs, _ := e.repo.Submissions(ctx, 1)
		if subs[0].FileName != "Акт приёмки.PDF" || subs[0].FileSize != int64(len("%PDF-1.7 pdf-данные")) || e.files.Count() != 1 {
			t.Errorf("файл: %+v, на диске %d", subs[0], e.files.Count())
		}
		if e.repo.Events(1)[0].Details["file"] != "Акт приёмки.PDF" {
			t.Errorf("журнал: %+v", e.repo.Events(1)[0].Details)
		}
		f, err := e.svc.OpenFile(ctx, headA, 1, subs[0].ID)
		if err != nil || f.Name != "Акт приёмки.PDF" {
			t.Fatalf("скачивание: %+v, %v", f, err)
		}
		f.Body.Close()
	})

	rejects := []struct {
		name   string
		actor  models.User
		status domain.Status
		in     SubmitInput
		want   *models.RuleError
	}{
		{"пустое доказательство", headA, domain.StatusInProgress, SubmitInput{Note: ""}, models.ErrNoteRequired},
		{"только пробелы", headA, domain.StatusInProgress, SubmitInput{Note: " \n\t "}, models.ErrNoteRequired},
		{"слишком длинный текст", headA, domain.StatusInProgress, SubmitInput{Note: strings.Repeat("я", 5001)}, models.ErrNoteTooLong},
		{"начальник не сдаёт", chief, domain.StatusInProgress, SubmitInput{Note: "x"}, models.ErrForbidden},
		{"помощник не сдаёт", assistant, domain.StatusInProgress, SubmitInput{Note: "x"}, models.ErrForbidden},
		{"уже на проверке", headA, domain.StatusInReview, SubmitInput{Note: "x"}, models.ErrInvalidTransition},
		{"уже исполнено", headA, domain.StatusDone, SubmitInput{Note: "x"}, models.ErrInvalidTransition},
		{"исполняемый файл", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "virus.exe", Body: strings.NewReader("MZ")}}, models.ErrFileType},
		{"файл без расширения", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "noext", Body: strings.NewReader("a")}}, models.ErrFileType},
		{"имя из одного пути", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "../", Body: strings.NewReader("a")}}, models.ErrFileType},
		{"файл больше предела", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "big.zip", Body: strings.NewReader("PK\x03\x04" + strings.Repeat("0", MaxFileSize))}}, models.ErrFileTooLarge},
		{".exe под видом .pdf", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "акт.pdf", Body: strings.NewReader("MZ\x90\x00\x03\x00")}}, models.ErrFileContent},
		{".exe под видом .txt", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "отчёт.txt", Body: strings.NewReader("MZ\x90\x00\x03\x00")}}, models.ErrFileContent},
		{"картинка под видом .docx", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "отчёт.docx", Body: strings.NewReader("\x89PNG\r\n\x1a\n")}}, models.ErrFileContent},
		{"имя из одних невидимых символов", headA, domain.StatusInProgress, SubmitInput{Note: "x", File: &Upload{Name: "\u202e\u200b", Body: strings.NewReader("a")}}, models.ErrFileType},
	}
	for _, c := range rejects {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv()
			e.put(1, c.status, 50, day(20))
			before, _ := e.repo.ByID(ctx, 1)
			is(t, e.svc.Submit(ctx, c.actor, 1, c.in), c.want)
			after, _ := e.repo.ByID(ctx, 1)
			subs, _ := e.repo.Submissions(ctx, 1)
			if after.Status != before.Status || len(subs) != 0 || len(e.repo.Events(1)) != 0 || e.files.Count() != 0 {
				t.Errorf("отказ оставил следы: статус %s, сдач %d, событий %d, файлов %d", after.Status, len(subs), len(e.repo.Events(1)), e.files.Count())
			}
		})
	}

	t.Run("чужое поручение: файл не остаётся на диске", func(t *testing.T) {
		e := newEnv()
		e.put(1, domain.StatusInProgress, 50, day(20))
		in := SubmitInput{Note: "x", File: &Upload{Name: "a.pdf", Body: strings.NewReader("%PDF-data")}}
		if err := e.svc.Submit(ctx, headB, 1, in); !errors.Is(err, models.ErrNotFound) {
			t.Errorf("%v", err)
		}
		if e.files.Count() != 0 {
			t.Error("файл остался на диске после отказа")
		}
	})

	t.Run("сбой БД: файл убирается", func(t *testing.T) {
		e := newEnv()
		e.put(1, domain.StatusInProgress, 50, day(20))
		e.repo.FailApply = errors.New("БД недоступна")
		in := SubmitInput{Note: "x", File: &Upload{Name: "a.pdf", Body: strings.NewReader("%PDF-data")}}
		if err := e.svc.Submit(ctx, headA, 1, in); err == nil {
			t.Fatal("ожидалась ошибка")
		}
		if e.files.Count() != 0 {
			t.Error("файл остался на диске после сбоя записи")
		}
	})
}

func TestApprove(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusInReview, 90, day(10)) // срок прошёл: подтвердить всё равно можно
	e.put(2, domain.StatusInProgress, 50, day(20))
	e.put(3, domain.StatusNew, 0, day(20))
	e.put(4, domain.StatusDone, 100, day(20))

	is(t, e.svc.Approve(ctx, headA, 1), models.ErrForbidden)
	is(t, e.svc.Approve(ctx, assistant, 1), models.ErrForbidden)
	for _, id := range []int{2, 3, 4} {
		is(t, e.svc.Approve(ctx, chief, id), models.ErrInvalidTransition)
	}
	if err := e.svc.Approve(ctx, chief, 1); err != nil {
		t.Fatal(err)
	}
	a, _ := e.repo.ByID(ctx, 1)
	if a.Status != domain.StatusDone || a.Progress != 100 || a.CompletedAt == nil || !a.CompletedAt.Equal(testNow) {
		t.Errorf("после подтверждения: %+v", a)
	}
	ev := e.repo.Events(1)
	if len(ev) != 1 || ev[0].Action != domain.ActionAssignmentApproved || ev[0].ActorID != chief.ID {
		t.Errorf("журнал: %+v", ev)
	}
	is(t, e.svc.Approve(ctx, chief, 1), models.ErrInvalidTransition)
}

func TestReturn(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusInReview, 90, day(20))
	e.put(2, domain.StatusInProgress, 50, day(20))

	is(t, e.svc.Return(ctx, chief, 1, ""), models.ErrReasonRequired)
	is(t, e.svc.Return(ctx, chief, 1, "   "), models.ErrReasonRequired)
	is(t, e.svc.Return(ctx, chief, 1, strings.Repeat("я", 1001)), models.ErrReasonTooLong)
	is(t, e.svc.Return(ctx, headA, 1, "нет"), models.ErrForbidden)
	is(t, e.svc.Return(ctx, assistant, 1, "нет"), models.ErrForbidden)
	is(t, e.svc.Return(ctx, chief, 2, "не сдано"), models.ErrInvalidTransition)
	if a, _ := e.repo.ByID(ctx, 1); a.Status != domain.StatusInReview || len(e.repo.Events(1)) != 0 {
		t.Fatal("отказы изменили поручение")
	}

	if err := e.svc.Return(ctx, chief, 1, " Нужен подписанный акт "); err != nil {
		t.Fatal(err)
	}
	a, _ := e.repo.ByID(ctx, 1)
	if a.Status != domain.StatusInProgress || a.Progress != 90 || a.CompletedAt != nil {
		t.Errorf("после возврата: %+v", a)
	}
	ev := e.repo.Events(1)
	if len(ev) != 1 || ev[0].Action != domain.ActionAssignmentReturned || ev[0].Details["reason"] != "Нужен подписанный акт" {
		t.Errorf("журнал: %+v", ev)
	}
	// после возврата исполнитель снова может сдать
	if err := e.svc.Submit(ctx, headA, 1, SubmitInput{Note: "Акт подписан"}); err != nil {
		t.Errorf("повторная сдача: %v", err)
	}
	if subs, _ := e.repo.Submissions(ctx, 1); len(subs) != 1 {
		t.Errorf("сдач: %d", len(subs))
	}
}

func TestPostpone(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusInProgress, 40, day(10)) // уже просрочено
	e.put(2, domain.StatusDone, 100, day(10))

	is(t, e.svc.Postpone(ctx, assistant, 1, "2026-12-25", ""), models.ErrReasonRequired)
	is(t, e.svc.Postpone(ctx, assistant, 1, "завтра", "причина"), models.ErrBadDate)
	is(t, e.svc.Postpone(ctx, assistant, 1, "2026-12-16", "причина"), models.ErrDueInPast)
	is(t, e.svc.Postpone(ctx, assistant, 1, "2026-12-10", "причина"), models.ErrDueInPast)
	is(t, e.svc.Postpone(ctx, chief, 1, "2026-12-25", "причина"), models.ErrForbidden)
	is(t, e.svc.Postpone(ctx, headA, 1, "2026-12-25", "причина"), models.ErrForbidden)
	is(t, e.svc.Postpone(ctx, assistant, 2, "2026-12-25", "причина"), models.ErrInvalidTransition) // исполненное
	if a, _ := e.repo.ByID(ctx, 1); !a.DueOn.Equal(day(10)) || a.DeadlineChanges != 0 {
		t.Fatal("отказы изменили срок")
	}

	if err := e.svc.Postpone(ctx, assistant, 1, "2026-12-25", " Задержка поставки "); err != nil {
		t.Fatal(err)
	}
	a, _ := e.repo.ByID(ctx, 1)
	if !a.DueOn.Equal(day(25)) || a.DeadlineChanges != 1 || a.Status != domain.StatusInProgress {
		t.Errorf("после переноса: %+v", a)
	}
	ev := e.repo.Events(1)
	if len(ev) != 1 || ev[0].Action != domain.ActionAssignmentDeadlineChanged || ev[0].ActorID != assistant.ID ||
		ev[0].Details["from"] != "2026-12-10" || ev[0].Details["to"] != "2026-12-25" || ev[0].Details["reason"] != "Задержка поставки" {
		t.Errorf("журнал: %+v", ev)
	}
	is(t, e.svc.Postpone(ctx, assistant, 1, "2026-12-25", "ещё раз"), models.ErrDueUnchanged)
	if err := e.svc.Postpone(ctx, assistant, 1, "2026-12-28", "Ещё один перенос"); err != nil {
		t.Fatal(err)
	}
	if a, _ := e.repo.ByID(ctx, 1); a.DeadlineChanges != 2 {
		t.Errorf("переносов: %d", a.DeadlineChanges)
	}
	if v, _ := e.svc.All(ctx, assistant, ListQuery{}); v[0].DeadlineChanges != 2 {
		t.Errorf("в списке: %+v", v[0])
	}
}

// Полный сценарий демо плюс возврат: каждый шаг в журнале, статусы по правилам.
func TestFullScenario(t *testing.T) {
	e := newEnv()
	made, err := e.svc.Create(ctx, assistant, CreateInput{Title: "Обновить схему сети", AssigneeID: 3, GivenByID: 1, DueOn: "2026-12-24"})
	if err != nil {
		t.Fatal(err)
	}
	id := made.ID
	steps := []struct {
		name string
		run  func() error
		want domain.Status
	}{
		{"принято", func() error { return e.svc.Accept(ctx, headA, id) }, domain.StatusInProgress},
		{"прогресс", func() error { return e.svc.SetProgress(ctx, headA, id, 70) }, domain.StatusInProgress},
		{"сдано", func() error { return e.svc.Submit(ctx, headA, id, SubmitInput{Note: "Схема обновлена"}) }, domain.StatusInReview},
		{"возвращено", func() error { return e.svc.Return(ctx, chief, id, "Не хватает узла 7") }, domain.StatusInProgress},
		{"сдано снова", func() error { return e.svc.Submit(ctx, headA, id, SubmitInput{Note: "Узел 7 добавлен"}) }, domain.StatusInReview},
		{"срок перенесён", func() error { return e.svc.Postpone(ctx, assistant, id, "2026-12-29", "Праздники") }, domain.StatusInReview},
		{"подтверждено", func() error { return e.svc.Approve(ctx, chief, id) }, domain.StatusDone},
	}
	for _, s := range steps {
		if err := s.run(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if a, _ := e.repo.ByID(ctx, id); a.Status != s.want {
			t.Fatalf("%s: статус %s, ожидался %s", s.name, a.Status, s.want)
		}
	}
	want := []string{
		domain.ActionAssignmentCreated, domain.ActionAssignmentAccepted, domain.ActionAssignmentProgressChanged,
		domain.ActionAssignmentSubmitted, domain.ActionAssignmentReturned, domain.ActionAssignmentSubmitted,
		domain.ActionAssignmentDeadlineChanged, domain.ActionAssignmentApproved,
	}
	got := e.repo.Actions(id)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("журнал:\n%v\nожидалось:\n%v", got, want)
	}
	if a, _ := e.repo.ByID(ctx, id); a.Progress != 100 || a.DeadlineChanges != 1 {
		t.Errorf("итог: %+v", a)
	}
	// после подтверждения любые действия закрыты
	is(t, e.svc.Accept(ctx, headA, id), models.ErrInvalidTransition)
	is(t, e.svc.Return(ctx, chief, id, "поздно"), models.ErrInvalidTransition)
	is(t, e.svc.Postpone(ctx, assistant, id, "2026-12-31", "поздно"), models.ErrInvalidTransition)
}

func TestDetail(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusInReview, 90, day(20))
	_ = e.svc.Return(ctx, chief, 1, "Доработать")
	_ = e.svc.Submit(ctx, headA, 1, SubmitInput{Note: "Доработано", File: &Upload{Name: "акт.pdf", Body: strings.NewReader("%PDF-x")}})

	d, err := e.svc.Detail(ctx, chief, 1)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != domain.StatusInReview || len(d.Submissions) != 1 || d.Submissions[0].FileName != "акт.pdf" || len(d.History) != 2 {
		t.Errorf("карточка: %+v", d)
	}
	if d.History[0].Action != domain.ActionAssignmentReturned || d.History[0].Details["reason"] != "Доработать" {
		t.Errorf("история: %+v", d.History)
	}
	if !strings.HasSuffix(d.Submissions[0].CreatedAt, "+05:00") {
		t.Errorf("время должно быть по Душанбе: %s", d.Submissions[0].CreatedAt)
	}
	if got := d.Allowed; len(got) != 2 || got[0] != domain.CommandApprove || got[1] != domain.CommandReturn {
		t.Errorf("доступно начальнику: %v", got)
	}

	if d, _ := e.svc.Detail(ctx, headA, 1); len(d.Allowed) != 0 {
		t.Errorf("исполнителю на проверке ничего не доступно: %v", d.Allowed)
	}
	if d, _ := e.svc.Detail(ctx, assistant, 1); !slices.Equal(d.Allowed, []domain.Command{domain.CommandPostpone, domain.CommandProject}) {
		t.Errorf("помощнику: %v", d.Allowed)
	}
	if _, err := e.svc.Detail(ctx, headB, 1); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("чужая карточка: %v", err)
	}
	if _, err := e.svc.Detail(ctx, chief, 404); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("нет такого: %v", err)
	}
	if d, _ := e.svc.Detail(ctx, headA, 1); d.Submissions == nil || d.History == nil || d.Allowed == nil {
		t.Error("пустые списки должны быть [], не null")
	}
}

func TestOpenFileAccess(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusInProgress, 50, day(20))
	_ = e.svc.Submit(ctx, headA, 1, SubmitInput{Note: "с файлом", File: &Upload{Name: "a.pdf", Body: strings.NewReader("%PDF-data")}})
	e.put(2, domain.StatusInProgress, 50, day(20))
	_ = e.svc.Submit(ctx, headA, 2, SubmitInput{Note: "без файла"})

	for _, u := range []models.User{chief, assistant, headA} {
		f, err := e.svc.OpenFile(ctx, u, 1, 1)
		if err != nil {
			t.Errorf("%s: %v", u.Role, err)
			continue
		}
		f.Body.Close()
	}
	if _, err := e.svc.OpenFile(ctx, headB, 1, 1); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("чужой файл: %v", err)
	}
	if _, err := e.svc.OpenFile(ctx, chief, 2, 2); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("сдача без файла: %v", err)
	}
	if _, err := e.svc.OpenFile(ctx, chief, 1, 2); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("сдача другого поручения: %v", err)
	}
}

// «Файла нет на диске» — 404, любой другой сбой чтения — не «не найдено», а ошибка сервера (её пишут в лог).
func TestOpenFileMissingVersusBroken(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusInProgress, 50, day(20))
	_ = e.svc.Submit(ctx, headA, 1, SubmitInput{Note: "с файлом", File: &Upload{Name: "a.pdf", Body: strings.NewReader("%PDF-data")}})

	broken := errors.New("доступ запрещён")
	e.files.OpenErr = broken
	_, err := e.svc.OpenFile(ctx, chief, 1, 1)
	if err == nil || errors.Is(err, models.ErrNotFound) || !errors.Is(err, broken) {
		t.Errorf("сбой чтения: %v", err)
	}
	e.files.OpenErr = nil
	clear(e.files.Data)
	if _, err := e.svc.OpenFile(ctx, chief, 1, 1); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("файла нет на диске: %v", err)
	}
}

func TestOptions(t *testing.T) {
	e := newEnv()
	o, err := e.svc.Options(ctx, assistant)
	if err != nil || o.Today != "2026-12-17" || len(o.Executors) != 2 || len(o.Chiefs) != 1 {
		t.Errorf("%+v, %v", o, err)
	}
	for _, u := range []models.User{chief, headA} {
		if _, err := e.svc.Options(ctx, u); !errors.Is(err, models.ErrForbidden) {
			t.Errorf("%s: %v", u.Role, err)
		}
	}
}

// Два одновременных «Подтвердить»: проходит одно, второе видит уже новый статус.
func TestConcurrentApprove(t *testing.T) {
	e := newEnv()
	e.put(1, domain.StatusInReview, 90, day(20))
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = e.svc.Approve(ctx, chief, 1)
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else if !errors.Is(err, models.ErrInvalidTransition) {
			t.Errorf("неожиданная ошибка: %v", err)
		}
	}
	if ok != 1 || len(e.repo.Events(1)) != 1 {
		t.Errorf("успешных %d, событий %d", ok, len(e.repo.Events(1)))
	}
}
