package router

// Проекты через настоящие router, middleware, handler и service: кто что может, коды ошибок
// и привязка поручения к проекту. Подменён только репозиторий.

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

const projectJSON = `{"name":"Новый проект","partner":"ООО «Сеть»","contract":"Д-1","stage":"Монтаж","departmentId":1,
	"status":"in_work","progress":30,"startOn":"2026-12-01","endOn":"2027-02-01","description":"Описание"}`

// projectWith — тело проекта с заменой одного поля (значение — готовый фрагмент JSON).
func projectWith(field, value string) string {
	body := projectJSON
	i := strings.Index(body, `"`+field+`":`)
	j := i + len(field) + 3
	k := j
	for depth := 0; k < len(body); k++ {
		if body[k] == '"' {
			depth ^= 1
		}
		if depth == 0 && (body[k] == ',' || body[k] == '}') {
			break
		}
	}
	return body[:j] + value + body[k:]
}

func storeWithProject(t *testing.T) (http.Handler, *http.Cookie, map[string]*http.Cookie) {
	t.Helper()
	app := newApp(t, newUsers(), false)
	s := sessions(t, app)
	if rec := jsonReq("POST", "/api/projects", projectJSON).send(app, s["assistant"]); rec.Code != http.StatusCreated {
		t.Fatalf("создание проекта: %d %s", rec.Code, rec.Body)
	}
	return app, s["assistant"], s
}

func TestProjectAccessMatrix(t *testing.T) {
	const ok, created, noContent, unauth, forbidden = 200, 201, 204, 401, 403
	cases := []struct {
		name string
		req  request
		want map[string]int
	}{
		{"список", jsonReq("GET", "/api/projects", ""),
			map[string]int{"аноним": unauth, "chief": ok, "assistant": ok, "head_a": forbidden}},
		{"карточка", jsonReq("GET", "/api/projects/1", ""),
			map[string]int{"аноним": unauth, "chief": ok, "assistant": ok, "head_a": forbidden}},
		{"создать", jsonReq("POST", "/api/projects", projectWith("name", `"Второй проект"`)),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": created, "head_a": forbidden}},
		{"изменить", jsonReq("PUT", "/api/projects/1", projectWith("progress", "55")),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": noContent, "head_a": forbidden}},
		{"сменить проект у поручения", jsonReq("POST", "/api/assignments/3/project", `{"projectId":1}`),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": noContent, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
	}
	for _, c := range cases {
		for who, want := range c.want {
			t.Run(c.name+"/"+who, func(t *testing.T) {
				app, _, _ := storeWithProject(t) // свежее приложение с проектом 1 для каждой клетки
				if rec := c.req.send(app, loginAs(t, app, who)); rec.Code != want {
					t.Errorf("код %d, ожидался %d (%s)", rec.Code, want, rec.Body)
				}
			})
		}
	}
}

// Отказ по роли не должен ничего менять: проверяем состояние после запрещённых запросов.
func TestForbiddenProjectWritesChangeNothing(t *testing.T) {
	app, _, s := storeWithProject(t)
	for _, who := range []string{"chief", "head_a", "head_b", "admin"} {
		jsonReq("POST", "/api/projects", projectWith("name", `"Чужой"`)).send(app, s[who])
		jsonReq("PUT", "/api/projects/1", projectWith("progress", "99")).send(app, s[who])
		jsonReq("POST", "/api/assignments/3/project", `{"projectId":1}`).send(app, s[who])
	}
	list := decode[struct {
		Items []models.ProjectView `json:"items"`
	}](t, jsonReq("GET", "/api/projects", "").send(app, s["chief"]).Body)
	if len(list.Items) != 1 || list.Items[0].Progress != 30 || list.Items[0].Assignments != 0 {
		t.Errorf("проекты после запретов: %+v", list.Items)
	}
}

func TestProjectCreateAndUpdateOverHTTP(t *testing.T) {
	app, _, s := storeWithProject(t)
	card := func(who string) models.ProjectDetail {
		rec := jsonReq("GET", "/api/projects/1", "").send(app, s[who])
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: код %d", who, rec.Code)
		}
		return decode[models.ProjectDetail](t, rec.Body)
	}
	d := card("chief")
	if d.Name != "Новый проект" || d.Department != "Отдел А" || d.Status != "in_work" || d.EndOn != "2027-02-01" || len(d.History) != 1 {
		t.Errorf("карточка: %+v", d)
	}
	if len(d.Allowed) != 0 {
		t.Errorf("начальнику править нельзя: %v", d.Allowed)
	}
	if got := card("assistant").Allowed; len(got) != 1 || got[0] != domain.CommandProjectEdit {
		t.Errorf("помощнику можно править: %v", got)
	}

	if rec := jsonReq("PUT", "/api/projects/1", projectWith("status", `"completed"`)).send(app, s["assistant"]); rec.Code != http.StatusNoContent {
		t.Fatalf("правка: %d %s", rec.Code, rec.Body)
	}
	d = card("chief")
	if d.Status != "completed" || len(d.History) != 2 || d.History[1].Action != domain.ActionProjectUpdated {
		t.Errorf("после правки: %+v", d)
	}
	// срок договора: без него в ответе поля нет, после правки — дата, пустая строка снимает срок; тело без поля срок не задаёт
	if d.ContractUntil != "" {
		t.Errorf("срок договора не вводили: %q", d.ContractUntil)
	}
	withTerm := projectWith("status", `"completed"`)
	withTerm = strings.Replace(withTerm, `"contract":"Д-1"`, `"contract":"Д-1","contractUntil":"2027-05-31"`, 1)
	if rec := jsonReq("PUT", "/api/projects/1", withTerm).send(app, s["assistant"]); rec.Code != http.StatusNoContent {
		t.Fatalf("срок договора: %d %s", rec.Code, rec.Body)
	}
	if d = card("assistant"); d.ContractUntil != "2027-05-31" || len(d.History) != 3 {
		t.Errorf("срок договора в карточке: %q, записей истории %d", d.ContractUntil, len(d.History))
	}
	if rec := jsonReq("PUT", "/api/projects/1", projectWith("status", `"completed"`)).send(app, s["assistant"]); rec.Code != http.StatusNoContent {
		t.Fatalf("снятие срока договора: %d %s", rec.Code, rec.Body)
	}
	if d = card("assistant"); d.ContractUntil != "" {
		t.Errorf("срок договора снят, а в карточке %q", d.ContractUntil)
	}
	// то же самое ещё раз: изменений нет
	rec := jsonReq("PUT", "/api/projects/1", projectWith("status", `"completed"`)).send(app, s["assistant"])
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "project_no_changes" {
		t.Errorf("правка без изменений: %d %s", rec.Code, rec.Body)
	}
	// нет такого проекта
	if rec := jsonReq("PUT", "/api/projects/77", projectJSON).send(app, s["assistant"]); rec.Code != http.StatusNotFound {
		t.Errorf("нет проекта: %d", rec.Code)
	}
	if rec := jsonReq("GET", "/api/projects/77", "").send(app, s["chief"]); rec.Code != http.StatusNotFound {
		t.Errorf("карточка несуществующего: %d", rec.Code)
	}
	if rec := jsonReq("GET", "/api/projects/abc", "").send(app, s["chief"]); rec.Code != http.StatusNotFound {
		t.Errorf("карточка по адресу abc: %d", rec.Code)
	}
}

func TestProjectValidationOverHTTP(t *testing.T) {
	app, _, s := storeWithProject(t)
	cases := []struct {
		name, body string
		status     int
		code       string
	}{
		{"нет названия", projectWith("name", `""`), 422, "project_name_required"},
		{"повтор названия", projectJSON, 409, "project_name_taken"},
		{"нет отдела", projectWith("departmentId", `0`), 422, "project_department_invalid"},
		{"чужой отдел", projectWith("departmentId", `42`), 422, "project_department_invalid"},
		{"статус не из списка", projectWith("status", `"done"`), 422, "project_status_invalid"},
		{"прогресс больше 100", projectWith("progress", `101`), 422, "project_progress_out_of_range"},
		{"прогресс меньше 0", projectWith("progress", `-5`), 422, "project_progress_out_of_range"},
		{"прогресс строкой", projectWith("progress", `"40"`), 422, "project_progress_invalid"},
		{"прогресс дробью", projectWith("progress", `4.5`), 422, "project_progress_invalid"},
		{"прогресс null", projectWith("progress", `null`), 422, "project_progress_invalid"},
		{"окончание раньше начала", projectWith("endOn", `"2026-11-30"`), 422, "project_dates_order"},
		{"нет даты начала", projectWith("startOn", `""`), 422, "bad_date"},
		{"мусор вместо даты", projectWith("endOn", `"завтра"`), 422, "bad_date"},
		{"мусор вместо срока договора", projectWith("contract", `"Д-1","contractUntil":"осенью"`), 422, "bad_date"},
	}
	for _, c := range cases {
		rec := jsonReq("POST", "/api/projects", c.body).send(app, s["assistant"])
		if rec.Code != c.status || errorCode(t, rec) != c.code {
			t.Errorf("%s: код %d, %s (ожидалось %d %s)", c.name, rec.Code, rec.Body, c.status, c.code)
		}
	}
	// без поля progress тело не должно стать нулём
	body := strings.Replace(projectJSON, `"progress":30,`, "", 1)
	if rec := jsonReq("POST", "/api/projects", strings.Replace(body, "Новый проект", "Без прогресса", 1)).send(app, s["assistant"]); rec.Code != 422 || errorCode(t, rec) != "project_progress_invalid" {
		t.Errorf("без progress: %d %s", rec.Code, rec.Body)
	}
	// нечитаемое тело и не тот тип содержимого
	if rec := jsonReq("POST", "/api/projects", `{`).send(app, s["assistant"]); rec.Code != http.StatusBadRequest {
		t.Errorf("битый JSON: %d", rec.Code)
	}
	if rec := (request{method: "POST", path: "/api/projects", contentType: "text/plain", body: []byte(projectJSON)}).send(app, s["assistant"]); rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("не JSON: %d", rec.Code)
	}
	list := decode[struct {
		Items []models.ProjectView `json:"items"`
	}](t, jsonReq("GET", "/api/projects", "").send(app, s["chief"]).Body)
	if len(list.Items) != 1 {
		t.Errorf("после отказов проектов %d, ожидался один", len(list.Items))
	}
}

func TestAssignmentProjectBindingOverHTTP(t *testing.T) {
	app, _, s := storeWithProject(t)
	post := func(body string) *httptest.ResponseRecorder {
		return jsonReq("POST", "/api/assignments/3/project", body).send(app, s["assistant"])
	}
	card := func() models.AssignmentDetail {
		return decode[models.AssignmentDetail](t, jsonReq("GET", "/api/assignments/3", "").send(app, s["assistant"]).Body)
	}

	if rec := post(`{"projectId":1}`); rec.Code != http.StatusNoContent {
		t.Fatalf("привязка: %d %s", rec.Code, rec.Body)
	}
	if d := card(); d.Project != "Новый проект" || d.ProjectID != 1 {
		t.Errorf("карточка поручения: %q (%d)", d.Project, d.ProjectID)
	}
	// у исполнителя поручения проект виден названием, но менять его он не может
	if d := decode[models.AssignmentDetail](t, jsonReq("GET", "/api/assignments/3", "").send(app, s["head_a"]).Body); d.Project != "Новый проект" ||
		len(d.Allowed) == 0 || func() bool {
		for _, c := range d.Allowed {
			if c == domain.CommandProject {
				return true
			}
		}
		return false
	}() {
		t.Errorf("исполнитель: проект %q, allowed %v", d.Project, d.Allowed)
	}
	// в карточке проекта есть это поручение
	if p := decode[models.ProjectDetail](t, jsonReq("GET", "/api/projects/1", "").send(app, s["chief"]).Body); len(p.Items) != 1 || p.Items[0].ID != 3 {
		t.Errorf("поручения проекта: %+v", p.Items)
	}

	for _, c := range []struct {
		name, body string
		status     int
		code       string
	}{
		{"тот же проект", `{"projectId":1}`, 422, "project_same"},
		{"нет такого проекта", `{"projectId":9}`, 422, "project_invalid"},
		{"ноль", `{"projectId":0}`, 422, "project_invalid"},
		{"строка", `{"projectId":"1"}`, 422, "project_invalid"},
		{"пустое тело: проект не снимается молча", `{}`, 422, "project_invalid"},
	} {
		if rec := post(c.body); rec.Code != c.status || errorCode(t, rec) != c.code {
			t.Errorf("%s: код %d, %s", c.name, rec.Code, rec.Body)
		}
	}
	if d := card(); d.Project != "Новый проект" {
		t.Errorf("после отказов проект сменился: %q", d.Project)
	}

	if rec := post(`{"projectId":null}`); rec.Code != http.StatusNoContent {
		t.Fatalf("снять: %d %s", rec.Code, rec.Body)
	}
	if d := card(); d.Project != "" || d.ProjectID != 0 {
		t.Errorf("после снятия: %q", d.Project)
	}
	if rec := post(`{"projectId":null}`); rec.Code != 422 || errorCode(t, rec) != "project_same" {
		t.Errorf("снять снятое: %d %s", rec.Code, rec.Body)
	}
	// оба изменения в журнале поручения и в общем журнале
	hist := card().History
	if len(hist) != 2 || hist[0].Action != domain.ActionAssignmentProjectChanged || hist[1].Details["to"] != "" || hist[1].Details["from"] != "Новый проект" {
		t.Errorf("история: %+v", hist)
	}
	if rec := jsonReq("POST", "/api/assignments/404/project", `{"projectId":1}`).send(app, s["assistant"]); rec.Code != http.StatusNotFound {
		t.Errorf("нет поручения: %d", rec.Code)
	}
}

func TestNewAssignmentWithProjectOverHTTP(t *testing.T) {
	app, _, s := storeWithProject(t)
	create := func(project string) *httptest.ResponseRecorder {
		return jsonReq("POST", "/api/assignments",
			`{"title":"Суть","assigneeId":4,"givenById":1,"dueOn":"2026-12-30"`+project+`}`).send(app, s["assistant"])
	}
	for _, project := range []string{``, `,"projectId":null`} {
		if rec := create(project); rec.Code != http.StatusCreated {
			t.Errorf("без проекта %q: %d %s", project, rec.Code, rec.Body)
		}
	}
	rec := create(`,"projectId":1`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("с проектом: %d %s", rec.Code, rec.Body)
	}
	id := decode[struct{ ID int }](t, rec.Body).ID
	if d := decode[models.AssignmentDetail](t, jsonReq("GET", "/api/assignments/"+strconv.Itoa(id), "").send(app, s["assistant"]).Body); d.Project != "Новый проект" {
		t.Errorf("проект нового поручения: %q", d.Project)
	}
	if rec := create(`,"projectId":99`); rec.Code != 422 || errorCode(t, rec) != "project_invalid" {
		t.Errorf("несуществующий проект: %d %s", rec.Code, rec.Body)
	}
	// справочники формы содержат проекты
	opts := decode[models.AssignmentOptions](t, jsonReq("GET", "/api/assignments/options", "").send(app, s["assistant"]).Body)
	if len(opts.Projects) != 1 || opts.Projects[0].Name != "Новый проект" {
		t.Errorf("проекты в справочниках: %+v", opts.Projects)
	}
}

func TestDashboardHasProjectsBlockOnlyForChief(t *testing.T) {
	app, _, s := storeWithProject(t)
	rec := jsonReq("GET", "/api/dashboard", "").send(app, s["chief"])
	d := decode[models.Dashboard](t, rec.Body)
	if d.Projects.Total != 1 || d.Projects.Counts["in_work"] != 1 || len(d.Projects.Items) != 1 || d.Projects.Items[0].EndOn != "2027-02-01" || d.Projects.Active != 1 || d.Projects.Partners != 1 {
		t.Errorf("блок проектов: %+v", d.Projects)
	}
	for _, who := range []string{"assistant", "head_a"} {
		if rec := jsonReq("GET", "/api/dashboard", "").send(app, s[who]); rec.Code != http.StatusForbidden {
			t.Errorf("%s: дашборд %d", who, rec.Code)
		}
	}
}

func TestJournalShowsProjectEvents(t *testing.T) {
	app, _, s := storeWithProject(t)
	jsonReq("POST", "/api/assignments/3/project", `{"projectId":1}`).send(app, s["assistant"])
	rec := jsonReq("GET", "/api/activity", "").send(app, s["assistant"])
	page := decode[models.ActivityPage](t, rec.Body)
	var created, changed bool
	for _, e := range page.Items {
		created = created || e.Action == domain.ActionProjectCreated && e.ProjectID == 1 && e.ProjectName == "Новый проект" && e.AssignmentID == 0
		changed = changed || e.Action == domain.ActionAssignmentProjectChanged && e.AssignmentID == 3
	}
	if !created || !changed {
		t.Errorf("в журнале нет событий проекта: %+v", page.Items)
	}
	// фильтр по новым действиям принимается, поиск находит проект по названию
	for _, path := range []string{"/api/activity?action=project_created", "/api/activity?action=project_updated", "/api/activity?action=order_project_changed", "/api/activity?q=новый+проект"} {
		if rec := jsonReq("GET", path, "").send(app, s["chief"]); rec.Code != http.StatusOK {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	if got := decode[models.ActivityPage](t, jsonReq("GET", "/api/activity?q=новый+проект", "").send(app, s["chief"]).Body); len(got.Items) != 2 {
		// создание проекта и смена проекта у поручения (в ней название лежит в details.to)
		t.Errorf("поиск по названию проекта: %d записей", len(got.Items))
	}
}
