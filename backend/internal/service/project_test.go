package service

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

// projectEnv — проекты и поручения на одной подставной БД: 17.12.2026, отделы «Отдел А» (1) и «Отдел Б» (2).
type projectEnv struct {
	env
	projects *ProjectService
}

func newProjectEnv() projectEnv {
	e := newEnv()
	return projectEnv{env: e, projects: NewProjectService(e.repo, clock.Fixed(testNow))}
}

func validProject() ProjectInput {
	return ProjectInput{
		Name: "Связь в горных районах", Partner: "ООО «Высота»", Contract: "Д-2026/021", Stage: "Монтаж",
		DepartmentID: 1, Status: domain.ProjectOnTrack, Progress: 40, StartOn: "2026-10-01", EndOn: "2027-03-01",
		Description: "Вышки в горных посёлках.",
	}
}

func TestProjectCreateAndRead(t *testing.T) {
	e := newProjectEnv()
	in := validProject()
	in.Name = "  Связь в горных районах  "
	id, err := e.projects.Create(ctx, assistant, in)
	if err != nil {
		t.Fatal(err)
	}
	d, err := e.projects.Detail(ctx, chief, id)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "Связь в горных районах" || d.Department != "Отдел А" || d.StartOn != "2026-10-01" || d.EndOn != "2027-03-01" ||
		d.Status != "on_track" || d.Progress != 40 || d.Description != "Вышки в горных посёлках." {
		t.Errorf("карточка: %+v", d)
	}
	if len(d.Items) != 0 || len(d.History) != 1 || d.History[0].Action != domain.ActionProjectCreated {
		t.Errorf("пустой проект: поручений %d, история %+v", len(d.Items), d.History)
	}
	if got := d.Allowed; len(got) != 0 {
		t.Errorf("начальнику править нельзя: %v", got)
	}
	if d, _ := e.projects.Detail(ctx, assistant, id); !slices.Equal(d.Allowed, []domain.Command{domain.CommandProjectEdit}) {
		t.Errorf("помощнику можно править: %v", d.Allowed)
	}
	// «создан» записан от помощника, время — момент запроса
	if ev := e.repo.ProjectEvents(id); len(ev) != 1 || ev[0].ActorID != assistant.ID || !ev[0].At.Equal(testNow) {
		t.Errorf("журнал проекта: %+v", ev)
	}
}

func TestProjectWriteOnlyAssistant(t *testing.T) {
	e := newProjectEnv()
	id, _ := e.projects.Create(ctx, assistant, validProject())
	for _, who := range []models.User{chief, headA} {
		if _, err := e.projects.Create(ctx, who, validProject()); err == nil {
			t.Errorf("%s создал проект", who.Role)
		} else {
			is(t, err, models.ErrForbidden)
		}
		is(t, e.projects.Update(ctx, who, id, validProject()), models.ErrForbidden)
	}
	// читает начальник и помощник, исполнитель — нет
	for _, who := range []models.User{chief, assistant} {
		if _, err := e.projects.List(ctx, who); err != nil {
			t.Errorf("%s: %v", who.Role, err)
		}
		if _, err := e.projects.Detail(ctx, who, id); err != nil {
			t.Errorf("%s: %v", who.Role, err)
		}
	}
	if _, err := e.projects.List(ctx, headA); err == nil {
		t.Error("исполнитель увидел список")
	} else {
		is(t, err, models.ErrForbidden)
	}
	if _, err := e.projects.Detail(ctx, headA, id); err == nil {
		t.Error("исполнитель открыл карточку")
	} else {
		is(t, err, models.ErrForbidden)
	}
	if len(e.repo.ProjectsList) != 1 {
		t.Errorf("проектов %d, ожидался один", len(e.repo.ProjectsList))
	}
}

func TestProjectValidation(t *testing.T) {
	cases := []struct {
		name string
		edit func(*ProjectInput)
		want *models.RuleError
	}{
		{"нет названия", func(p *ProjectInput) { p.Name = "  " }, models.ErrProjectNameRequired},
		{"длинное название", func(p *ProjectInput) { p.Name = strings.Repeat("я", 151) }, models.ErrProjectNameTooLong},
		{"нет компании", func(p *ProjectInput) { p.Partner = "" }, models.ErrProjectPartnerRequired},
		{"нет договора", func(p *ProjectInput) { p.Contract = "" }, models.ErrProjectContractRequired},
		{"нет этапа", func(p *ProjectInput) { p.Stage = "" }, models.ErrProjectStageRequired},
		{"нет отдела", func(p *ProjectInput) { p.DepartmentID = 0 }, models.ErrProjectDepartment},
		{"чужой отдел", func(p *ProjectInput) { p.DepartmentID = 99 }, models.ErrProjectDepartment},
		{"неизвестный статус", func(p *ProjectInput) { p.Status = "done" }, models.ErrProjectStatus},
		{"пустой статус", func(p *ProjectInput) { p.Status = "" }, models.ErrProjectStatus},
		{"прогресс меньше нуля", func(p *ProjectInput) { p.Progress = -1 }, models.ErrProjectProgressRange},
		{"прогресс больше 100", func(p *ProjectInput) { p.Progress = 101 }, models.ErrProjectProgressRange},
		{"нет начала", func(p *ProjectInput) { p.StartOn = "" }, models.ErrBadDate},
		{"нет окончания", func(p *ProjectInput) { p.EndOn = "" }, models.ErrBadDate},
		{"не дата", func(p *ProjectInput) { p.EndOn = "31.12.2026" }, models.ErrBadDate},
		{"окончание раньше начала", func(p *ProjectInput) { p.StartOn, p.EndOn = "2026-12-02", "2026-12-01" }, models.ErrProjectDatesOrder},
		{"длинное описание", func(p *ProjectInput) { p.Description = strings.Repeat("я", 1001) }, models.ErrProjectDescTooLong},
	}
	for _, c := range cases {
		e := newProjectEnv()
		in := validProject()
		c.edit(&in)
		if _, err := e.projects.Create(ctx, assistant, in); err == nil {
			t.Errorf("%s: проект создан", c.name)
		} else {
			t.Run(c.name+"/создание", func(t *testing.T) { is(t, err, c.want) })
		}
		if len(e.repo.ProjectsList) != 0 || len(e.repo.Log) != 0 {
			t.Errorf("%s: после отказа в БД остались данные", c.name)
		}
		// правка тех же полей отказывает так же и ничего не меняет
		id, _ := e.projects.Create(ctx, assistant, validProject())
		err := e.projects.Update(ctx, assistant, id, in)
		t.Run(c.name+"/правка", func(t *testing.T) { is(t, err, c.want) })
		if got := e.repo.ProjectsList[0]; got.Name != "Связь в горных районах" || len(e.repo.ProjectEvents(id)) != 1 {
			t.Errorf("%s: правка с ошибкой изменила проект: %+v", c.name, got)
		}
	}
}

func TestProjectBoundaryValues(t *testing.T) {
	e := newProjectEnv()
	for _, p := range []int{0, 100} {
		in := validProject()
		in.Name, in.Progress = fmt.Sprintf("Проект %d%%", p), p
		if _, err := e.projects.Create(ctx, assistant, in); err != nil {
			t.Errorf("прогресс %d: %v", p, err)
		}
	}
	in := validProject()
	in.Name, in.StartOn, in.EndOn, in.Description = "Один день", "2026-12-17", "2026-12-17", ""
	if _, err := e.projects.Create(ctx, assistant, in); err != nil {
		t.Errorf("начало и окончание в один день, без описания: %v", err)
	}
}

// Название уникально без учёта регистра и пробелов по краям (в базе это индекс по lower(btrim(name))).
func TestProjectNameIsUniqueIgnoringCaseAndSpaces(t *testing.T) {
	e := newProjectEnv()
	base := validProject()
	if _, err := e.projects.Create(ctx, assistant, base); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{strings.ToUpper(base.Name), strings.ToLower(base.Name), "  " + base.Name + "  "} {
		in := validProject()
		in.Name = name
		_, err := e.projects.Create(ctx, assistant, in)
		is(t, err, models.ErrProjectNameTaken)
	}
	other := validProject()
	other.Name = "Другой проект"
	second, err := e.projects.Create(ctx, assistant, other)
	if err != nil {
		t.Fatal(err)
	}
	rename := other
	rename.Name = strings.ToUpper(base.Name)
	is(t, e.projects.Update(ctx, assistant, second, rename), models.ErrProjectNameTaken)
}

func TestProjectNameIsUnique(t *testing.T) {
	e := newProjectEnv()
	first, _ := e.projects.Create(ctx, assistant, validProject())
	_, err := e.projects.Create(ctx, assistant, validProject())
	is(t, err, models.ErrProjectNameTaken)

	other := validProject()
	other.Name = "Другой"
	second, _ := e.projects.Create(ctx, assistant, other)
	// переименовать второй в название первого нельзя, оставить своё — можно
	rename := other
	rename.Name = validProject().Name
	is(t, e.projects.Update(ctx, assistant, second, rename), models.ErrProjectNameTaken)
	keep := other
	keep.Progress = 70
	if err := e.projects.Update(ctx, assistant, second, keep); err != nil {
		t.Errorf("своё название: %v", err)
	}
	_ = first
}

// Срок договора необязателен: пустой — «не указан», дата хранится и попадает в историю как было → стало.
func TestProjectContractUntil(t *testing.T) {
	e := newProjectEnv()
	id, err := e.projects.Create(ctx, assistant, validProject()) // без срока
	if err != nil {
		t.Fatal(err)
	}
	if d, _ := e.projects.Detail(ctx, chief, id); d.ContractUntil != "" {
		t.Errorf("срок договора не вводили, а в карточке %q", d.ContractUntil)
	}

	in := validProject()
	in.ContractUntil = " 2027-06-30 "
	if err := e.projects.Update(ctx, assistant, id, in); err != nil {
		t.Fatal(err)
	}
	if d, _ := e.projects.Detail(ctx, chief, id); d.ContractUntil != "2027-06-30" {
		t.Errorf("срок договора в карточке: %q", d.ContractUntil)
	}
	changes, _ := e.repo.ProjectEvents(id)[1].Details["changes"].([]projectChange)
	if want := []projectChange{{Field: "contractUntil", To: "2027-06-30"}}; !slices.Equal(changes, want) {
		t.Errorf("история: %+v, ожидалось %+v", changes, want)
	}

	// перенос и снятие срока тоже в истории
	in.ContractUntil = "2027-09-30"
	if err := e.projects.Update(ctx, assistant, id, in); err != nil {
		t.Fatal(err)
	}
	in.ContractUntil = ""
	if err := e.projects.Update(ctx, assistant, id, in); err != nil {
		t.Fatal(err)
	}
	ev := e.repo.ProjectEvents(id)
	moved, _ := ev[2].Details["changes"].([]projectChange)
	cleared, _ := ev[3].Details["changes"].([]projectChange)
	if !slices.Equal(moved, []projectChange{{Field: "contractUntil", From: "2027-06-30", To: "2027-09-30"}}) ||
		!slices.Equal(cleared, []projectChange{{Field: "contractUntil", From: "2027-09-30"}}) {
		t.Errorf("перенос %+v, снятие %+v", moved, cleared)
	}
	if d, _ := e.projects.Detail(ctx, chief, id); d.ContractUntil != "" {
		t.Errorf("срок договора снят, а в карточке %q", d.ContractUntil)
	}

	// не дата — отказ, ничего не меняется
	in.ContractUntil = "через год"
	is(t, e.projects.Update(ctx, assistant, id, in), models.ErrBadDate)
	other := in
	other.Name = "Другой"
	if _, err := e.projects.Create(ctx, assistant, other); err == nil {
		t.Error("проект со сроком договора «через год» создан")
	}
	if len(e.repo.ProjectEvents(id)) != 4 {
		t.Errorf("отказ записан в историю: %d событий", len(e.repo.ProjectEvents(id)))
	}
}

func TestProjectUpdateWritesHistory(t *testing.T) {
	e := newProjectEnv()
	id, _ := e.projects.Create(ctx, assistant, validProject())

	next := validProject()
	next.Status, next.Progress, next.DepartmentID = domain.ProjectDelayed, 55, 2
	next.EndOn, next.Description = "2027-04-01", "Новое описание."
	if err := e.projects.Update(ctx, assistant, id, next); err != nil {
		t.Fatal(err)
	}
	ev := e.repo.ProjectEvents(id)
	if len(ev) != 2 || ev[1].Action != domain.ActionProjectUpdated || ev[1].ActorID != assistant.ID {
		t.Fatalf("журнал: %+v", ev)
	}
	changes, _ := ev[1].Details["changes"].([]projectChange)
	want := []projectChange{
		{Field: "department", From: "Отдел А", To: "Отдел Б"},
		{Field: "status", From: "on_track", To: "delayed"},
		{Field: "progress", From: "40", To: "55"},
		{Field: "endOn", From: "2027-03-01", To: "2027-04-01"},
		{Field: "description"}, // текст описания в историю не пишется
	}
	if !slices.Equal(changes, want) {
		t.Errorf("изменения:\n%+v\nожидалось\n%+v", changes, want)
	}
	// карточка показывает историю от старых к новым и свежее обновление
	d, _ := e.projects.Detail(ctx, chief, id)
	if len(d.History) != 2 || d.History[1].Action != domain.ActionProjectUpdated || d.Progress != 55 || d.Department != "Отдел Б" {
		t.Errorf("карточка: %+v", d)
	}

	// те же значения: ничего не изменилось, история не растёт
	is(t, e.projects.Update(ctx, assistant, id, next), models.ErrProjectNoChanges)
	if got := len(e.repo.ProjectEvents(id)); got != 2 {
		t.Errorf("событий %d после правки без изменений", got)
	}
	if err := e.projects.Update(ctx, assistant, 404, next); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("нет такого проекта: %v", err)
	}
}

func TestProjectDeadlineAndList(t *testing.T) {
	e := newProjectEnv()
	mk := func(name, status, end string) {
		in := validProject()
		in.Name, in.Status, in.EndOn = name, status, end
		if _, err := e.projects.Create(ctx, assistant, in); err != nil {
			t.Fatal(err)
		}
	}
	// сегодня 17.12.2026 (по Душанбе)
	mk("Просрочен", domain.ProjectDelayed, "2026-12-15")
	mk("Скоро", domain.ProjectOnTrack, "2026-12-19")
	mk("Далеко", domain.ProjectInWork, "2027-02-01")
	mk("Готов", domain.ProjectCompleted, "2026-12-01")

	list, err := e.projects.List(ctx, chief)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*domain.Deadline{}
	var order []string
	for _, p := range list {
		got[p.Name] = p.Deadline
		order = append(order, p.Name)
	}
	if d := got["Просрочен"]; d == nil || d.Kind != domain.DeadlineOverdue || d.Days != 2 {
		t.Errorf("просрочен: %+v", d)
	}
	if d := got["Скоро"]; d == nil || d.Kind != domain.DeadlineSoon || d.Days != 2 {
		t.Errorf("скоро: %+v", d)
	}
	if got["Далеко"] != nil || got["Готов"] != nil {
		t.Errorf("у далёкого и завершённого метки нет: %+v %+v", got["Далеко"], got["Готов"])
	}
	// задержка раньше остальных, завершённые в конце
	if !slices.Equal(order, []string{"Просрочен", "Далеко", "Скоро", "Готов"}) {
		t.Errorf("порядок: %v", order)
	}
}

func TestDashboardProjects(t *testing.T) {
	today := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	end := func(day int) *time.Time { d := time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC); return &d }
	list := []models.Project{
		{ID: 1, Name: "Д", Status: "on_track", Progress: 10, EndOn: end(30)},
		{ID: 2, Name: "Б", Status: "at_risk", Progress: 20, EndOn: end(20)},
		{ID: 3, Name: "А", Partner: "ООО «Связь»", Status: "completed", Progress: 100, EndOn: end(1)}, // завершён: не в таблице
		{ID: 4, Name: "Г", Status: "delayed", Progress: 30, EndOn: end(15)},                           // срок прошёл: ближе всех
		{ID: 5, Name: "Е", Status: "in_work", Progress: 40},                                           // без даты окончания: в конце
		{ID: 6, Name: "В", Status: "in_work", Progress: 50, EndOn: end(20)},                           // та же дата, что у «Б»: по названию
		{ID: 7, Name: "Ж", Status: "on_track", Progress: 60, EndOn: end(28)},
	}
	for i := range list { // компании: две у незавершённых («ООО «Сеть»» дважды, регистр и пробелы не важны), одна у завершённого
		if list[i].Partner == "" {
			list[i].Partner = []string{"ООО «Сеть»", " ооо «сеть» ", "ИП Петров"}[i%3]
		}
	}
	got := dashboardProjects(list, today)
	if got.Total != 7 || got.Counts["on_track"] != 2 || got.Counts["in_work"] != 2 || got.Counts["delayed"] != 1 ||
		got.Counts["at_risk"] != 1 || got.Counts["completed"] != 1 {
		t.Errorf("по статусам: %+v", got)
	}
	var names []string
	for _, p := range got.Items {
		names = append(names, p.Name)
	}
	// завершённый «А» в таблицу не попадает; «Е» без даты окончания последний
	if !slices.Equal(names, []string{"Г", "Б", "В", "Ж", "Д", "Е"}) {
		t.Errorf("таблица: %v", names)
	}
	if got.Active != 6 {
		t.Errorf("активных проектов: %d", got.Active)
	}
	if got.Partners != 2 {
		t.Errorf("компаний у активных: %d", got.Partners)
	}
	if d := got.Items[0].Deadline; d == nil || d.Kind != domain.DeadlineOverdue || d.Days != 2 {
		t.Errorf("метка у просроченного: %+v", d)
	}
	if got.Items[1].EndOn != "2026-12-20" || got.Items[1].Progress != 20 || got.Items[1].Partner == "" {
		t.Errorf("поля строки: %+v", got.Items[1])
	}
	if last := got.Items[len(got.Items)-1]; last.EndOn != "" || last.Deadline != nil {
		t.Errorf("проект без даты окончания: %+v", last)
	}
	if empty := dashboardProjects(nil, today); empty.Total != 0 || empty.Items == nil || empty.Active != 0 || empty.Partners != 0 || len(empty.Counts) != 5 {
		t.Errorf("пусто: %+v", empty)
	}
}

// --- привязка поручения к проекту ---

func (e projectEnv) twoProjects(t *testing.T) (a, b int) {
	t.Helper()
	first := validProject()
	second := validProject()
	second.Name = "Второй проект"
	var err error
	if a, err = e.projects.Create(ctx, assistant, first); err != nil {
		t.Fatal(err)
	}
	if b, err = e.projects.Create(ctx, assistant, second); err != nil {
		t.Fatal(err)
	}
	return a, b
}

func TestSetProjectChangesAndClears(t *testing.T) {
	e := newProjectEnv()
	a, b := e.twoProjects(t)
	e.put(1, domain.StatusInProgress, 20, day(30))

	if err := e.svc.SetProject(ctx, assistant, 1, &a); err != nil {
		t.Fatal(err)
	}
	if d, _ := e.svc.Detail(ctx, assistant, 1); d.Project != "Связь в горных районах" || d.ProjectID != a {
		t.Errorf("карточка после привязки: %q (%d)", d.Project, d.ProjectID)
	}
	if err := e.svc.SetProject(ctx, assistant, 1, &b); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.SetProject(ctx, assistant, 1, nil); err != nil {
		t.Fatal(err)
	}
	if d, _ := e.svc.Detail(ctx, assistant, 1); d.Project != "" || d.ProjectID != 0 {
		t.Errorf("после снятия: %q (%d)", d.Project, d.ProjectID)
	}

	// каждое изменение — запись в журнал: из какого проекта в какой, пусто — без проекта
	ev := e.repo.Events(1)
	if len(ev) != 3 {
		t.Fatalf("событий %d: %v", len(ev), e.repo.Actions(1))
	}
	wantDetails := []map[string]any{
		{"from": "", "to": "Связь в горных районах"},
		{"from": "Связь в горных районах", "to": "Второй проект"},
		{"from": "Второй проект", "to": ""},
	}
	for i, w := range wantDetails {
		if ev[i].Action != domain.ActionAssignmentProjectChanged || ev[i].ActorID != assistant.ID ||
			ev[i].Details["from"] != w["from"] || ev[i].Details["to"] != w["to"] {
			t.Errorf("событие %d: %+v, ожидалось %v", i, ev[i], w)
		}
	}
	// статус, прогресс и срок поручения не тронуты
	if cur, _ := e.repo.ByID(ctx, 1); cur.Status != domain.StatusInProgress || cur.Progress != 20 || !cur.DueOn.Equal(day(30)) {
		t.Errorf("поручение изменилось: %+v", cur)
	}
}

func TestSetProjectRules(t *testing.T) {
	e := newProjectEnv()
	a, _ := e.twoProjects(t)
	e.put(1, domain.StatusNew, 0, day(30))
	e.put(2, domain.StatusDone, 100, day(10))
	missing := 404

	// только помощник; исполнитель и начальник получают отказ и ничего не меняют
	for _, who := range []models.User{chief, headA, headB} {
		is(t, e.svc.SetProject(ctx, who, 1, &a), models.ErrForbidden)
	}
	is(t, e.svc.SetProject(ctx, assistant, 1, &missing), models.ErrProjectInvalid)
	if err := e.svc.SetProject(ctx, assistant, 404, &a); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("нет такого поручения: %v", err)
	}
	is(t, e.svc.SetProject(ctx, assistant, 1, nil), models.ErrProjectSame) // проекта и не было
	if err := e.svc.SetProject(ctx, assistant, 1, &a); err != nil {
		t.Fatal(err)
	}
	is(t, e.svc.SetProject(ctx, assistant, 1, &a), models.ErrProjectSame)
	if got := e.repo.Actions(1); len(got) != 1 {
		t.Errorf("журнал после отказов: %v", got)
	}

	// архивное поручение не меняется: сначала вернуть из архива
	if err := e.svc.Archive(ctx, assistant, 2); err != nil {
		t.Fatal(err)
	}
	is(t, e.svc.SetProject(ctx, assistant, 2, &a), models.ErrArchived)
	if err := e.svc.Unarchive(ctx, assistant, 2); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.SetProject(ctx, assistant, 2, &a); err != nil {
		t.Errorf("исполненное, но не в архиве: %v", err)
	}

	// помощнику действие показывается в allowed, исполнителю и начальнику нет
	list, _ := e.svc.All(ctx, assistant, ListQuery{})
	if !slices.Contains(list[0].Allowed, domain.CommandProject) {
		t.Errorf("allowed помощника: %v", list[0].Allowed)
	}
	if d, _ := e.svc.Detail(ctx, chief, 1); slices.Contains(d.Allowed, domain.CommandProject) {
		t.Errorf("allowed начальника: %v", d.Allowed)
	}
	if d, _ := e.svc.Detail(ctx, headA, 1); slices.Contains(d.Allowed, domain.CommandProject) {
		t.Errorf("allowed исполнителя: %v", d.Allowed)
	}
}

func TestCreateAssignmentWithOptionalProject(t *testing.T) {
	e := newProjectEnv()
	a, _ := e.twoProjects(t)
	in := CreateInput{Title: "Новое", AssigneeID: headA.ID, GivenByID: chief.ID, DueOn: "2026-12-30"}

	madeWithout, err := e.svc.Create(ctx, assistant, in)
	if err != nil {
		t.Fatal(err)
	}
	without := madeWithout.ID
	in.ProjectID = &a
	madeWith, err := e.svc.Create(ctx, assistant, in)
	if err != nil {
		t.Fatal(err)
	}
	with := madeWith.ID
	if d, _ := e.svc.Detail(ctx, assistant, without); d.Project != "" || d.ProjectID != 0 {
		t.Errorf("без проекта: %q", d.Project)
	}
	d, _ := e.svc.Detail(ctx, assistant, with)
	if d.Project != "Связь в горных районах" || d.ProjectID != a {
		t.Errorf("с проектом: %q (%d)", d.Project, d.ProjectID)
	}
	// проект указан в записи «создано», отдельного события о смене проекта нет
	if ev := e.repo.Events(with); len(ev) != 1 || ev[0].Action != domain.ActionAssignmentCreated || ev[0].Details["project"] != "Связь в горных районах" {
		t.Errorf("журнал: %+v", ev)
	}
	// в карточке проекта поручение появилось, в проекте оно одно
	if p, _ := e.projects.Detail(ctx, chief, a); len(p.Items) != 1 || p.Items[0].ID != with || p.Assignments != 1 {
		t.Errorf("карточка проекта: %+v", p.Items)
	}

	// несуществующий проект: поручение не заводится
	missing := 404
	in.ProjectID = &missing
	before := len(e.repo.Items)
	_, err = e.svc.Create(ctx, assistant, in)
	is(t, err, models.ErrProjectInvalid)
	if len(e.repo.Items) != before {
		t.Error("поручение заведено при несуществующем проекте")
	}
}

func TestProjectCardListsOnlyLiveAssignments(t *testing.T) {
	e := newProjectEnv()
	a, b := e.twoProjects(t)
	e.put(1, domain.StatusInProgress, 10, day(10)) // просрочено
	e.put(2, domain.StatusDone, 100, day(10))
	e.put(3, domain.StatusNew, 0, day(30))
	for id, project := range map[int]int{1: a, 2: a, 3: b} {
		if err := e.svc.SetProject(ctx, assistant, id, &project); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.svc.Archive(ctx, assistant, 2); err != nil {
		t.Fatal(err)
	}
	d, err := e.projects.Detail(ctx, chief, a)
	if err != nil {
		t.Fatal(err)
	}
	// архивное не показывается, как и в списках; у строки метка срока и статус считает сервер
	if len(d.Items) != 1 || d.Items[0].ID != 1 || d.Assignments != 1 || !d.Items[0].Overdue || d.Items[0].Deadline == nil {
		t.Errorf("поручения проекта: %+v", d.Items)
	}
	// исполнитель чужие поручения проекта через карточку проекта не получит: карточка закрыта ему целиком
	if _, err := e.projects.Detail(ctx, headB, a); err == nil {
		t.Error("исполнитель открыл карточку проекта")
	}
}

// Ответственный проекта — начальник его отдела; у проекта без отдела ответственного нет.
// «Последнее обновление» — поле updatedAt: время последнего изменения проекта, в часовом поясе Службы.
func TestProjectListShowsHeadAndLastUpdate(t *testing.T) {
	e := newProjectEnv()
	if _, err := e.projects.Create(ctx, assistant, validProject()); err != nil { // отдел 1 — «Отдел А», начальник «Исполнитель А»
		t.Fatal(err)
	}
	e.repo.ProjectsList = append(e.repo.ProjectsList, models.Project{ID: 90, Name: "Старый", Partner: "ООО", Status: "in_work", UpdatedAt: testNow.Add(-48 * time.Hour)})
	list, err := e.projects.List(ctx, chief)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]models.ProjectView{}
	for _, p := range list {
		byName[p.Name] = p
	}
	if p := byName["Связь в горных районах"]; p.Head != "Исполнитель А" || p.Department != "Отдел А" || p.UpdatedAt != "2026-12-17T15:00:00+05:00" {
		t.Errorf("проект с отделом: head %q, отдел %q, обновлён %q", p.Head, p.Department, p.UpdatedAt)
	}
	if p := byName["Старый"]; p.Head != "" || p.UpdatedAt != "2026-12-15T15:00:00+05:00" {
		t.Errorf("проект без отдела: head %q, обновлён %q", p.Head, p.UpdatedAt)
	}
	// то же в карточке
	d, err := e.projects.Detail(ctx, chief, byName["Связь в горных районах"].ID)
	if err != nil || d.Head != "Исполнитель А" {
		t.Errorf("карточка: %+v, %v", d.Head, err)
	}
}
