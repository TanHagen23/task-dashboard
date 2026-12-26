package router

// Фильтры списков «Поручения», «Архив» и «Мои поручения» через настоящие router, middleware, handler и service:
// каждое условие отдельно и вместе, проверка адреса, права по ролям и справочники фильтров.

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
)

// Сегодня в тестах — 17.12.2026. Заготовки (к двум из newStore, номера 3 и 4, срок 30.12, «новое»):
//
//	11  head_a  в работе     срок 10.12 (просрочено)  Отдел А  «Альфа»  «Проверить ёмкость аккумуляторов»
//	12  head_a  на проверке  срок 14.12 (просрочено)  Отдел А  «Альфа»
//	13  head_b  новое        срок 20.12               Отдел Б  без проекта
//	14  head_b  исполнено    срок 05.12               Отдел Б  «Бета»
//	15  head_b  в работе     срок 17.12 (сегодня)     Отдел Б  «Бета»
//	16  head_a  исполнено, в архиве, срок 03.12       Отдел А  «Альфа»
func filtersApp(t *testing.T) (http.Handler, map[string]*http.Cookie) {
	t.Helper()
	users := newUsers()
	for login, dept := range map[string]string{"head_a": "Отдел А", "head_b": "Отдел Б"} {
		u := users[login]
		u.Department = dept
		u.FullName = "Исполнитель " + dept[len(dept)-2:]
		users[login] = u
	}
	app, store := newAppWithStore(t, users, false)
	put := func(id, assignee int, dept string, status domain.Status, dueDay int, project, title string) {
		item(store, id, assignee, status, dueDay)
		a := store.Items[id]
		a.Department, a.Project = dept, project
		if title != "" {
			a.Title = title
		}
		store.Items[id] = a
	}
	put(11, 3, "Отдел А", domain.StatusInProgress, 10, "Альфа", "Проверить ёмкость аккумуляторов")
	put(12, 3, "Отдел А", domain.StatusInReview, 14, "Альфа", "")
	put(13, 4, "Отдел Б", domain.StatusNew, 20, "", "")
	put(14, 4, "Отдел Б", domain.StatusDone, 5, "Бета", "")
	put(15, 4, "Отдел Б", domain.StatusInProgress, 17, "Бета", "")
	put(16, 3, "Отдел А", domain.StatusDone, 3, "Альфа", "")
	archivedAt := now
	a := store.Items[16]
	a.ArchivedAt = &archivedAt
	store.Items[16] = a
	store.ProjectsList = []models.Project{{ID: 1, Name: "Бета", Status: "in_work"}, {ID: 2, Name: "Альфа", Status: "on_track"}}
	return app, sessions(t, app)
}

func listIDs(t *testing.T, app http.Handler, who *http.Cookie, path string) []int {
	t.Helper()
	rec := jsonReq(http.MethodGet, path, "").send(app, who)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: код %d: %s", path, rec.Code, rec.Body)
	}
	var ids []int
	for _, a := range decode[struct {
		Items []models.AssignmentView `json:"items"`
	}](t, rec.Body).Items {
		ids = append(ids, a.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestAssignmentFiltersOneByOne(t *testing.T) {
	app, s := filtersApp(t)
	cases := []struct {
		query string
		want  []int
	}{
		{"", []int{3, 4, 11, 12, 13, 14, 15}}, // архивное (16) в списке «Поручения» не бывает никогда
		// статус: непересекающиеся группы дашборда (domain.BucketOf). Просроченное в работе (11) — в «Просрочено»,
		// на проверке со сроком в прошлом (12) — по-прежнему «На проверке»
		{"status=new", []int{3, 4, 13}},
		{"status=in_progress", []int{15}},
		{"status=in_review", []int{12}},
		{"status=done", []int{14}},
		{"status=overdue", []int{11}},
		// ответственный
		{"assignee=3", []int{3, 11, 12}},
		{"assignee=4", []int{4, 13, 14, 15}},
		{"assignee=99", nil}, // нет такого ответственного: пусто, а не ошибка
		// отдел и проект (название; регистр у проекта не важен)
		{"dept=" + url.QueryEscape("Отдел Б"), []int{13, 14, 15}},
		{"dept=" + url.QueryEscape("Нет такого"), nil},
		{"project=" + url.QueryEscape("Бета"), []int{14, 15}},
		{"project=" + url.QueryEscape("бета"), []int{14, 15}},
		// период срока включительно с обеих сторон
		{"from=2026-12-10&to=2026-12-17", []int{11, 12, 15}},
		{"from=2026-12-20", []int{3, 4, 13}},
		{"to=2026-12-05", []int{14}},
		{"from=2026-12-14&to=2026-12-14", []int{12}},
		// поиск: номер и суть, без учёта регистра и «ё»
		{"q=" + url.QueryEscape("ЕМКОСТЬ"), []int{11}},
		{"q=" + url.QueryEscape("ёмкость"), []int{11}},
		{"q=" + url.QueryEscape("ПР-2026-014"), []int{14}},
		{"q=" + url.QueryEscape("ничего подобного"), nil},
	}
	for _, c := range cases {
		for _, who := range []string{"chief", "assistant"} {
			if got := listIDs(t, app, s[who], "/api/assignments?"+c.query); !slices.Equal(got, c.want) {
				t.Errorf("%s ?%s: %v, ожидалось %v", who, c.query, got, c.want)
			}
		}
	}
}

// Условия складываются по «И»: каждое следующее сужает результат.
func TestAssignmentFiltersCombine(t *testing.T) {
	app, s := filtersApp(t)
	cases := []struct {
		query string
		want  []int
	}{
		{"status=in_progress&assignee=4", []int{15}},
		{"status=in_progress&dept=" + url.QueryEscape("Отдел Б") + "&project=" + url.QueryEscape("Бета") + "&from=2026-12-15", []int{15}},
		{"status=overdue&assignee=3&to=2026-12-12", []int{11}},
		{"status=overdue&assignee=4", nil},
		{"project=" + url.QueryEscape("Альфа") + "&q=" + url.QueryEscape("емкость") + "&status=overdue", []int{11}},
		{"assignee=3&dept=" + url.QueryEscape("Отдел Б"), nil}, // ответственный и отдел из разных мест
	}
	for _, c := range cases {
		if got := listIDs(t, app, s["chief"], "/api/assignments?"+c.query); !slices.Equal(got, c.want) {
			t.Errorf("?%s: %v, ожидалось %v", c.query, got, c.want)
		}
	}
}

func TestAssignmentFiltersRejectBadQuery(t *testing.T) {
	app, s := filtersApp(t)
	cases := []struct{ query, code string }{
		{"status=archived", "bad_filter"},
		{"status=" + url.QueryEscape("Просрочено"), "bad_filter"},
		{"assignee=abc", "bad_filter"},
		{"assignee=0", "bad_filter"},
		{"assignee=-3", "bad_filter"},
		{"from=2026-13-40", "bad_date"},
		{"to=17.12.2026", "bad_date"},
		{"from=2026-12-20&to=2026-12-10", "bad_filter"}, // «с» позже «по»
	}
	for _, path := range []string{"/api/assignments", "/api/assignments/archive"} {
		for _, c := range cases {
			rec := jsonReq(http.MethodGet, path+"?"+c.query, "").send(app, s["assistant"])
			if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != c.code {
				t.Errorf("%s?%s: код %d, %s; ожидался 422 %s", path, c.query, rec.Code, rec.Body, c.code)
			}
		}
	}
	rec := jsonReq(http.MethodGet, "/api/my/assignments?status=oops", "").send(app, s["head_a"])
	if rec.Code != http.StatusUnprocessableEntity || errorCode(t, rec) != "bad_filter" {
		t.Errorf("мои поручения, неизвестный статус: %d %s", rec.Code, rec.Body)
	}
}

// Права: фильтры не открывают списки не тем ролям и не показывают чужое исполнителю.
func TestAssignmentFiltersRespectRoles(t *testing.T) {
	app, s := filtersApp(t)
	const ok, unauth, forbidden = http.StatusOK, http.StatusUnauthorized, http.StatusForbidden
	filtered := "?status=in_progress&assignee=3&q=x&from=2026-12-01"
	paths := map[string]map[string]int{
		"/api/assignments":         {"аноним": unauth, "chief": ok, "assistant": ok, "head_a": forbidden},
		"/api/assignments/archive": {"аноним": unauth, "chief": ok, "assistant": ok, "head_a": forbidden},
		"/api/my/assignments":      {"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": ok},
		"/api/assignments/filters": {"аноним": unauth, "chief": ok, "assistant": ok, "head_a": ok},
	}
	for path, byWho := range paths {
		for who, want := range byWho {
			for _, q := range []string{"", filtered} {
				if rec := jsonReq(http.MethodGet, path+q, "").send(app, s[who]); rec.Code != want {
					t.Errorf("%s → %s%s: код %d, ожидался %d", who, path, q, rec.Code, want)
				}
			}
		}
	}

	// «Мои поручения»: сначала только свои, условия лишь сужают
	mine := func(who, query string) []int { return listIDs(t, app, s[who], "/api/my/assignments?"+query) }
	if got := mine("head_a", ""); !slices.Equal(got, []int{3, 11, 12}) {
		t.Errorf("head_a без фильтра: %v", got)
	}
	if got := mine("head_a", "assignee=4"); got != nil {
		t.Errorf("чужой ответственный через фильтр: %v", got)
	}
	if got := mine("head_a", "dept="+url.QueryEscape("Отдел Б")+"&project="+url.QueryEscape("Бета")); got != nil {
		t.Errorf("чужой отдел и проект через фильтр: %v", got)
	}
	if got := mine("head_a", "assignee=3&status=overdue"); !slices.Equal(got, []int{11}) {
		t.Errorf("свои просроченные: %v", got)
	}
	if got := mine("head_b", "status=overdue"); got != nil {
		t.Errorf("у head_b просроченных нет: %v", got)
	}
	if got := mine("head_b", "from=2026-12-17&to=2026-12-31&project="+url.QueryEscape("Бета")); !slices.Equal(got, []int{15}) {
		t.Errorf("head_b период и проект: %v", got)
	}
	// архивное в «Мои поручения» не попадает и по фильтру
	if got := mine("head_a", "status=done"); got != nil {
		t.Errorf("архивное поручение 16 в «Мои поручения»: %v", got)
	}
}

func TestArchiveListIsFilteredToo(t *testing.T) {
	app, s := filtersApp(t)
	archive := func(query string) []int { return listIDs(t, app, s["assistant"], "/api/assignments/archive?"+query) }
	if got := archive(""); !slices.Equal(got, []int{16}) {
		t.Errorf("архив: %v", got)
	}
	if got := archive("project=" + url.QueryEscape("Альфа") + "&assignee=3&status=done&to=2026-12-05"); !slices.Equal(got, []int{16}) {
		t.Errorf("архив с фильтрами: %v", got)
	}
	if got := archive("status=in_progress"); got != nil {
		t.Errorf("в архиве нет «в работе»: %v", got)
	}
	if got := archive("project=" + url.QueryEscape("Бета")); got != nil {
		t.Errorf("архив другого проекта: %v", got)
	}
	// из обычного списка архивное не появляется ни по какому фильтру
	if got := listIDs(t, app, s["chief"], "/api/assignments?project="+url.QueryEscape("Альфа")+"&status=done"); got != nil {
		t.Errorf("архивное в списке поручений: %v", got)
	}
}

func TestFilterOptionsByRole(t *testing.T) {
	app, s := filtersApp(t)
	get := func(who string) models.ListFilters {
		rec := jsonReq(http.MethodGet, "/api/assignments/filters", "").send(app, s[who])
		if strings.Contains(rec.Body.String(), "null") {
			t.Errorf("%s: пустой список пришёл как null: %s", who, rec.Body)
		}
		return decode[models.ListFilters](t, rec.Body)
	}
	for _, who := range []string{"chief", "assistant"} {
		f := get(who)
		if len(f.Assignees) != 2 || f.Assignees[0].FullName != "Исполнитель А" || f.Assignees[0].Department != "Отдел А" {
			t.Errorf("%s: ответственные %+v", who, f.Assignees)
		}
		if !slices.Equal(f.Departments, []string{"Отдел А", "Отдел Б"}) {
			t.Errorf("%s: отделы %v", who, f.Departments)
		}
		if !slices.Equal(f.Projects, []string{"Альфа", "Бета"}) {
			t.Errorf("%s: проекты %v", who, f.Projects)
		}
	}
	// исполнитель выбирает только из своего: себя, свой отдел и проекты своих неархивных поручений
	f := get("head_b")
	if len(f.Assignees) != 1 || f.Assignees[0].ID != 4 || !slices.Equal(f.Departments, []string{"Отдел Б"}) || !slices.Equal(f.Projects, []string{"Бета"}) {
		t.Errorf("head_b: %+v", f)
	}
	if f := get("head_a"); !slices.Equal(f.Projects, []string{"Альфа"}) || len(f.Assignees) != 1 || f.Assignees[0].ID != 3 {
		t.Errorf("head_a: %+v", f)
	}
}

// Пять значений фильтра «Статус» — те же непересекающиеся группы, что на дашборде: вместе дают весь список без повторов.
func TestStatusFilterGroupsAddUpToAll(t *testing.T) {
	app, s := filtersApp(t)
	all := listIDs(t, app, s["chief"], "/api/assignments")
	var union []int
	for _, st := range []string{"new", "in_progress", "in_review", "done", "overdue"} {
		union = append(union, listIDs(t, app, s["chief"], "/api/assignments?status="+st)...)
	}
	slices.Sort(union)
	if !slices.Equal(union, all) {
		t.Errorf("сумма групп %v, весь список %v", union, all)
	}
}
