package router

// «Журнал действий», «Отделы» и колокольчик через настоящие router, middleware, handler и service:
// права по ролям, что видит каждая роль, фильтры и страницы журнала.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
	"taskdashboard/internal/service"
	"taskdashboard/internal/testsupport"
)

// item кладёт поручение так, как его хранит БД. Сегодня в тестах — 17.12.2026.
func item(store *testsupport.MemRepo, id, assignee int, status domain.Status, dueDay int) {
	at := now.Add(-time24)
	a := models.Assignment{ID: id, Number: fmt.Sprintf("ПР-2026-%03d", id), Title: fmt.Sprintf("Поручение %d", id),
		AssigneeID: assignee, GivenOn: testsupport.Day(2026, 12, 1), DueOn: testsupport.Day(2026, 12, dueDay), Status: status}
	if status != domain.StatusNew {
		a.AcceptedAt = &at
		a.Progress = 10
	}
	if status == domain.StatusInReview || status == domain.StatusDone {
		a.SubmittedAt = &at
	}
	if status == domain.StatusDone {
		a.CompletedAt, a.Progress = &at, 100
	}
	store.Put(a)
}

func decode[T any](t *testing.T, rec interface{ Bytes() []byte }) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Bytes(), &v); err != nil {
		t.Fatalf("ответ не разобрать: %v: %s", err, rec.Bytes())
	}
	return v
}

func TestNewSectionsAccess(t *testing.T) {
	const ok, unauth, forbidden = http.StatusOK, http.StatusUnauthorized, http.StatusForbidden
	// администратор не видит ни журнал, ни отделы, ни колокольчик: ему открыты только «Пользователи»
	staff := map[string]int{"аноним": unauth, "chief": ok, "assistant": ok, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}
	everyone := map[string]int{"аноним": unauth, "chief": ok, "assistant": ok, "head_a": ok, "head_b": ok, "admin": forbidden}
	cases := map[string]map[string]int{
		"/api/activity": staff,
		// фильтр в адресе не открывает журнал исполнителю
		"/api/activity?executor=3&action=order_created": staff,
		"/api/departments":   staff,
		"/api/notifications": everyone,
	}
	app := newApp(t, newUsers(), false)
	s := sessions(t, app)
	for path, byWho := range cases {
		for who, want := range byWho {
			rec := jsonReq(http.MethodGet, path, "").send(app, s[who])
			if rec.Code != want {
				t.Errorf("%s → %s: код %d, ожидался %d (%s)", who, path, rec.Code, want, rec.Body)
			}
			if want == forbidden && errorCode(t, rec) != "forbidden" {
				t.Errorf("%s → %s: %s", who, path, rec.Body)
			}
		}
	}
	// только чтение: изменять нечего
	for _, path := range []string{"/api/activity", "/api/departments", "/api/notifications"} {
		if rec := jsonReq(http.MethodPost, path, "{}").send(app, s["assistant"]); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: код %d", path, rec.Code)
		}
	}
}

// Колокольчик: у каждой роли свои группы, поручение — не больше чем в одной, исполнитель видит только свои.
func TestNotificationsByRole(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	item(store, 3, 3, domain.StatusInReview, 20)   // А: на проверке, осталось 3 дня
	item(store, 4, 4, domain.StatusInProgress, 10) // Б: просрочено
	item(store, 5, 3, domain.StatusNew, 18)        // А: новое, остался 1 день
	item(store, 6, 3, domain.StatusInProgress, 30) // А: возвращено на доработку
	item(store, 7, 3, domain.StatusDone, 5)        // А: исполнено со старым сроком — нигде
	item(store, 8, 4, domain.StatusInProgress, 17) // Б: срок сегодня
	item(store, 9, 4, domain.StatusInProgress, 28) // Б: в работе, срок далеко — нигде
	store.Log = append(store.Log,
		testsupport.Logged{EntityID: 6, NewEvent: models.NewEvent{Action: domain.ActionAssignmentSubmitted, ActorID: 3, At: now.Add(-3 * time24)}},
		testsupport.Logged{EntityID: 6, NewEvent: models.NewEvent{Action: domain.ActionAssignmentReturned, ActorID: 1, At: now.Add(-2 * time24),
			Details: map[string]any{"reason": "Нужна таблица"}}},
		// 9 тоже возвращали, но потом сдали снова и вернули в работу не возвратом: не «возвращено»
		testsupport.Logged{EntityID: 9, NewEvent: models.NewEvent{Action: domain.ActionAssignmentReturned, ActorID: 1, At: now.Add(-5 * time24)}},
		testsupport.Logged{EntityID: 9, NewEvent: models.NewEvent{Action: domain.ActionAssignmentSubmitted, ActorID: 4, At: now.Add(-4 * time24)}},
	)
	s := sessions(t, app)

	type row struct {
		kind models.NotificationKind
		id   int
	}
	want := map[string][]row{
		"chief": {{models.NotifyInReview, 3}, {models.NotifyOverdue, 4}},
		// срок сегодня (8) помощник видит так же, как исполнитель: это самое срочное
		"assistant": {{models.NotifyOverdue, 4}, {models.NotifyDueSoon, 8}, {models.NotifyDueSoon, 5}, {models.NotifyDueSoon, 3}},
		"head_a":    {{models.NotifyReturned, 6}, {models.NotifyNew, 5}},
		"head_b":    {{models.NotifyOverdue, 4}, {models.NotifyDueSoon, 8}},
	}
	for who, rows := range want {
		rec := jsonReq(http.MethodGet, "/api/notifications", "").send(app, s[who])
		got := decode[models.Notifications](t, rec.Body)
		var have []row
		for _, n := range got.Items {
			have = append(have, row{n.Kind, n.ID})
		}
		if !slices.Equal(have, rows) || got.Count != len(rows) {
			t.Errorf("%s: %v (count %d), ожидалось %v", who, have, got.Count, rows)
		}
		if who == "head_a" && (got.Items[0].Reason != "Нужна таблица" || got.Items[1].Deadline == nil ||
			*got.Items[1].Deadline != (domain.Deadline{Kind: domain.DeadlineSoon, Days: 1})) {
			t.Errorf("head_a: причина и срок: %+v", got.Items)
		}
	}
}

func TestDepartments(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	store.EmptyDepartments = []string{"Отдел без начальника"}
	delete(store.Items, 4)
	item(store, 3, 3, domain.StatusNew, 30)         // в работе
	item(store, 5, 3, domain.StatusInProgress, 25)  // в работе
	item(store, 6, 3, domain.StatusInReview, 10)    // на проверке, хоть и просрочено (как на дашборде)
	item(store, 7, 3, domain.StatusInProgress, 10)  // просрочено
	item(store, 8, 3, domain.StatusDone, 10)        // исполнено
	item(store, 9, 3, domain.StatusDone, 10)        // исполнено, но в архиве — не считается
	item(store, 10, 4, domain.StatusInProgress, 16) // Б: просрочено
	archived := store.Items[9]
	archived.ArchivedAt, archived.ArchivedBy = archived.CompletedAt, "user-2"
	store.Put(archived)

	got := decode[struct {
		Items []models.DepartmentStats `json:"items"`
	}](t, jsonReq(http.MethodGet, "/api/departments", "").send(app, loginAs(t, app, "chief")).Body)
	want := []models.DepartmentStats{
		{ID: 1, Name: "Отдел А", Head: "Исполнитель А", InWork: 2, InReview: 1, Overdue: 1, Done: 1, Total: 5},
		{ID: 2, Name: "Отдел Б", Head: "Исполнитель Б", Overdue: 1, Total: 1},
		{ID: 100, Name: "Отдел без начальника"},
	}
	if !slices.Equal(got.Items, want) {
		t.Errorf("отделы:\n%+v\nожидалось\n%+v", got.Items, want)
	}
}

func TestProjects(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	store.ProjectsList = []models.Project{
		{ID: 1, Name: "Б-проект", Partner: "ООО «Сеть»", Contract: "Д-1", Stage: "Монтаж", Status: "on_track", Progress: 40, UpdatedAt: now},
		{ID: 2, Name: "А-проект", Partner: "ООО «Связь»", Contract: "Д-2", Stage: "Проектирование", Status: "at_risk", Progress: 10, UpdatedAt: now},
	}
	item(store, 3, 3, domain.StatusInProgress, 25)
	linked := store.Items[3]
	linked.Project = "Б-проект"
	store.Put(linked)
	s := sessions(t, app)
	for _, who := range []string{"chief", "assistant"} {
		rec := jsonReq(http.MethodGet, "/api/projects", "").send(app, s[who])
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: код %d", who, rec.Code)
		}
		got := decode[struct {
			Items []models.ProjectView `json:"items"`
		}](t, rec.Body)
		// сначала проект с риском, потом по плану; поручение считается у «Б-проект»
		if len(got.Items) != 2 || got.Items[0].Name != "А-проект" || got.Items[1].Name != "Б-проект" ||
			got.Items[0].Assignments != 0 || got.Items[1].Assignments != 1 || got.Items[1].Progress != 40 {
			t.Errorf("%s: %+v", who, got.Items)
		}
	}
	for _, who := range []string{"head_a", "head_b", "admin"} {
		if rec := jsonReq(http.MethodGet, "/api/projects", "").send(app, s[who]); rec.Code != http.StatusForbidden {
			t.Errorf("%s: код %d, ожидался 403", who, rec.Code)
		}
	}
	if rec := jsonReq(http.MethodGet, "/api/projects", "").send(app, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("без входа: код %d, ожидался 401", rec.Code)
	}
}

func TestJournal(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	store.Put(models.Assignment{ID: 3, Number: "ПР-2026-003", Title: "Отчёт о связи", AssigneeID: 3,
		GivenOn: testsupport.Day(2026, 12, 1), DueOn: testsupport.Day(2026, 12, 30), Status: domain.StatusNew})
	// 30 записей по поручению 4 (Б), раз в час до 16.12 18:00 UTC; потом три записи по 3 (А) у границы суток
	base := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for i := range 30 {
		store.Log = append(store.Log, testsupport.Logged{EntityID: 4, NewEvent: models.NewEvent{
			Action: domain.ActionAssignmentProgressChanged, ActorID: 4, At: base.Add(time.Duration(i) * time.Hour),
			Details: map[string]any{"from": i, "to": i + 1}}})
	}
	late16 := time.Date(2026, 12, 16, 18, 30, 0, 0, time.UTC)  // 23:30 по Душанбе, 16.12
	early17 := time.Date(2026, 12, 16, 19, 30, 0, 0, time.UTC) // 00:30 по Душанбе, 17.12
	store.Log = append(store.Log,
		testsupport.Logged{EntityID: 3, NewEvent: models.NewEvent{Action: domain.ActionAssignmentCreated, ActorID: 2, At: late16,
			Details: map[string]any{"project": "Проект Эхо"}}},
		testsupport.Logged{EntityID: 3, NewEvent: models.NewEvent{Action: domain.ActionAssignmentProjectChanged, ActorID: 2, At: late16.Add(-time.Hour),
			Details: map[string]any{"from": "Проект Эхо", "to": "Ёлка"}}},
		testsupport.Logged{EntityID: 3, NewEvent: models.NewEvent{Action: domain.ActionAssignmentReturned, ActorID: 1, At: early17,
			Details: map[string]any{"reason": "Добавьте ЁМКОСТЬ каналов"}}},
		testsupport.Logged{EntityID: 3, NewEvent: models.NewEvent{Action: domain.ActionAssignmentDeadlineChanged, ActorID: 2, At: now,
			Details: map[string]any{"from": "2026-12-20", "to": "2026-12-30", "reason": "Ждём данные"}}},
	)
	s := sessions(t, app)
	page := func(who, query string) (models.ActivityPage, int) {
		t.Helper()
		rec := jsonReq(http.MethodGet, "/api/activity"+query, "").send(app, s[who])
		if rec.Code != http.StatusOK {
			return models.ActivityPage{}, rec.Code
		}
		return decode[models.ActivityPage](t, rec.Body), rec.Code
	}
	actions := func(p models.ActivityPage) []string {
		var out []string
		for _, e := range p.Items {
			out = append(out, e.Action)
		}
		return out
	}

	first, _ := page("assistant", "")
	if first.Total != 34 || len(first.Items) != service.JournalPageSize || first.Page != 1 ||
		first.Items[0].Action != domain.ActionAssignmentDeadlineChanged || first.Items[0].Number != "ПР-2026-003" ||
		first.Items[0].Details["reason"] != "Ждём данные" || len(first.Executors) != 2 || len(first.Actions) != len(domain.JournalActions) {
		t.Fatalf("первая страница: total %d, %d строк, %+v", first.Total, len(first.Items), first.Items[0])
	}
	for i := 1; i < len(first.Items); i++ {
		if first.Items[i].At > first.Items[i-1].At {
			t.Fatalf("не новые сверху: %s после %s", first.Items[i].At, first.Items[i-1].At)
		}
	}
	if second, _ := page("chief", "?page=2"); second.Total != 34 || len(second.Items) != 9 || second.Page != 2 {
		t.Errorf("вторая страница: total %d, %d строк", second.Total, len(second.Items))
	}
	// страница за последней сжимается до последней, а не отдаёт пустоту при total > 0
	if beyond, _ := page("chief", "?page=9"); beyond.Total != 34 || beyond.Page != 2 || len(beyond.Items) != 9 {
		t.Errorf("за последней страницей: total %d, страница %d, %d строк", beyond.Total, beyond.Page, len(beyond.Items))
	}
	if empty, _ := page("chief", "?page=5&q=нет-такого-текста"); empty.Total != 0 || empty.Page != 1 || len(empty.Items) != 0 {
		t.Errorf("пустой результат: %+v", empty)
	}

	cases := []struct {
		query string
		want  []string
	}{
		{"?action=order_returned", []string{domain.ActionAssignmentReturned}},
		{"?executor=3", []string{domain.ActionAssignmentDeadlineChanged, domain.ActionAssignmentReturned, domain.ActionAssignmentCreated, domain.ActionAssignmentProjectChanged}},
		// период — календарные дни Душанбе: 00:30 17.12 уже 17-е, 23:30 16.12 ещё 16-е
		{"?executor=3&from=2026-12-17", []string{domain.ActionAssignmentDeadlineChanged, domain.ActionAssignmentReturned}},
		{"?executor=3&to=2026-12-16", []string{domain.ActionAssignmentCreated, domain.ActionAssignmentProjectChanged}},
		{"?from=2026-12-17&to=2026-12-17", []string{domain.ActionAssignmentDeadlineChanged, domain.ActionAssignmentReturned}},
		// поиск без учёта регистра и «ё»: по причине, сути, номеру
		{"?q=емкость", []string{domain.ActionAssignmentReturned}},
		{"?q=ОТЧЕТ&action=order_created", []string{domain.ActionAssignmentCreated}},
		{"?q=пр-2026-003&executor=4", nil},
		// проект в записях создания (details.project) и смены проекта (details.from и to), «ё» как «е»
		{"?q=эхо", []string{domain.ActionAssignmentCreated, domain.ActionAssignmentProjectChanged}},
		{"?q=елка", []string{domain.ActionAssignmentProjectChanged}},
		{"?q=эхо&action=order_created", []string{domain.ActionAssignmentCreated}},
	}
	for _, c := range cases {
		got, code := page("chief", c.query)
		if code != http.StatusOK || !slices.Equal(actions(got), c.want) || got.Total != len(c.want) {
			t.Errorf("%s: код %d, %v (total %d), ожидалось %v", c.query, code, actions(got), got.Total, c.want)
		}
	}

	for _, bad := range []string{"?action=drop_table", "?executor=1", "?executor=abc", "?page=0", "?from=17.12.2026", "?page=100001", "?page=9223372036854775807"} {
		rec := jsonReq(http.MethodGet, "/api/activity"+bad, "").send(app, s["chief"])
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: код %d (%s), ожидался 422", bad, rec.Code, rec.Body)
		}
	}
}

// Метка срока приходит в списках, карточке и на дашборде; у исполненных её нет.
func TestDeadlineInResponses(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	item(store, 3, 3, domain.StatusInProgress, 12) // сегодня 17.12: просрочено на 5 дней
	item(store, 4, 4, domain.StatusNew, 19)        // осталось 2 дня
	item(store, 5, 3, domain.StatusDone, 12)       // исполнено: без метки
	item(store, 6, 3, domain.StatusNew, 30)        // далеко: без метки
	s := sessions(t, app)

	want := map[int]*domain.Deadline{
		3: {Kind: domain.DeadlineOverdue, Days: 5},
		4: {Kind: domain.DeadlineSoon, Days: 2},
		5: nil,
		6: nil,
	}
	check := func(where string, got map[int]*domain.Deadline) {
		t.Helper()
		for id, d := range want {
			g, ok := got[id]
			if !ok || (d == nil) != (g == nil) || (d != nil && *d != *g) {
				t.Errorf("%s, поручение %d: %+v, ожидалось %+v", where, id, g, d)
			}
		}
	}
	collect := func(items []models.AssignmentView) map[int]*domain.Deadline {
		out := map[int]*domain.Deadline{}
		for _, a := range items {
			out[a.ID] = a.Deadline
		}
		return out
	}
	list := decode[struct {
		Items []models.AssignmentListItem `json:"items"`
	}](t, jsonReq(http.MethodGet, "/api/assignments", "").send(app, s["assistant"]).Body)
	var views []models.AssignmentView
	for _, a := range list.Items {
		views = append(views, a.AssignmentView)
	}
	check("список", collect(views))
	check("дашборд", collect(decode[models.Dashboard](t, jsonReq(http.MethodGet, "/api/dashboard", "").send(app, s["chief"]).Body).Items))
	card := decode[models.AssignmentDetail](t, jsonReq(http.MethodGet, "/api/assignments/3", "").send(app, s["head_a"]).Body)
	check("карточка", map[int]*domain.Deadline{3: card.Deadline, 4: want[4], 5: nil, 6: nil})
}
