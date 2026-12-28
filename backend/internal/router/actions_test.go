package router

// Действия над поручениями через настоящие router, middleware, handler и service:
// права по ролям, коды ошибок, загрузка и скачивание файла, обновление дашборда после действия.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
	"taskdashboard/internal/service"
	"taskdashboard/internal/testsupport"
)

type request struct {
	method, path string
	contentType  string
	body         []byte
}

func jsonReq(method, path, body string) request {
	return request{method: method, path: path, contentType: "application/json", body: []byte(body)}
}

func formReq(path, note, fileName, fileBody string) request {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("note", note)
	if fileName != "" {
		part, _ := w.CreateFormFile("file", fileName)
		_, _ = part.Write([]byte(fileBody))
	}
	_ = w.Close()
	return request{method: http.MethodPost, path: path, contentType: w.FormDataContentType(), body: buf.Bytes()}
}

func (q request) send(app http.Handler, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(q.method, q.path, bytes.NewReader(q.body))
	req.Header.Set("Sec-Fetch-Site", "same-origin") // запрос со страницы приложения (см. middleware.SameOrigin)
	if q.contentType != "" {
		req.Header.Set("Content-Type", q.contentType)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("ответ не JSON: %q", rec.Body)
	}
	return out.Error
}

// loginAs входит одним пользователем; «аноним» — без сессии.
func loginAs(t *testing.T, app http.Handler, who string) *http.Cookie {
	t.Helper()
	if who == "аноним" {
		return nil
	}
	return signIn(t, app, who)
}

// ids: поручение 3 принадлежит head_a, 4 — head_b.
func sessions(t *testing.T, app http.Handler) map[string]*http.Cookie {
	t.Helper()
	m := map[string]*http.Cookie{"аноним": nil}
	for _, login := range []string{"chief", "assistant", "head_a", "head_b", "admin"} {
		m[login] = signIn(t, app, login)
	}
	return m
}

// TestActionAccessMatrix: кто какое действие может выполнить. Для каждой клетки свежее приложение,
// чтобы действия не влияли друг на друга.
func TestActionAccessMatrix(t *testing.T) {
	const (
		ok, created, unauth, forbidden, notFound = 204, 201, 401, 403, 404
	)
	cases := []struct {
		name   string
		status domain.Status // статус поручения 3 перед действием
		req    request
		want   map[string]int
	}{
		{"создать", domain.StatusNew, jsonReq("POST", "/api/assignments", `{"title":"Суть","assigneeId":4,"givenById":1,"dueOn":"2026-12-30"}`),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": created, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
		{"справочники формы", domain.StatusNew, jsonReq("GET", "/api/assignments/options", ""),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": 200, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
		{"карточка", domain.StatusNew, jsonReq("GET", "/api/assignments/3", ""),
			map[string]int{"аноним": unauth, "chief": 200, "assistant": 200, "head_a": 200, "head_b": notFound, "admin": forbidden}},
		{"принято", domain.StatusNew, jsonReq("POST", "/api/assignments/3/accept", ""),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": ok, "head_b": notFound, "admin": forbidden}},
		{"прогресс", domain.StatusInProgress, jsonReq("POST", "/api/assignments/3/progress", `{"progress":40}`),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": ok, "head_b": notFound, "admin": forbidden}},
		{"сдать", domain.StatusInProgress, formReq("/api/assignments/3/submit", "Готово", "", ""),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": ok, "head_b": notFound, "admin": forbidden}},
		{"подтвердить", domain.StatusInReview, jsonReq("POST", "/api/assignments/3/approve", ""),
			map[string]int{"аноним": unauth, "chief": ok, "assistant": forbidden, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
		{"вернуть", domain.StatusInReview, jsonReq("POST", "/api/assignments/3/return", `{"reason":"Мало"}`),
			map[string]int{"аноним": unauth, "chief": ok, "assistant": forbidden, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
		{"перенести срок", domain.StatusInProgress, jsonReq("POST", "/api/assignments/3/postpone", `{"dueOn":"2026-12-31","reason":"Причина"}`),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": ok, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
	}
	for _, c := range cases {
		for who, want := range c.want {
			t.Run(c.name+"/"+who, func(t *testing.T) {
				app, store := newAppWithStore(t, newUsers(), false)
				prepare(store, c.status)
				if rec := c.req.send(app, loginAs(t, app, who)); rec.Code != want {
					t.Errorf("код %d, ожидался %d (%s)", rec.Code, want, rec.Body)
				}
			})
		}
	}
}

// prepare ставит поручение 3 в нужный статус так, как его хранит БД.
func prepare(store *testsupport.MemRepo, status domain.Status) {
	a := store.Items[3]
	a.Status = status
	at := now.Add(-time24)
	if status != domain.StatusNew {
		a.AcceptedAt = &at
		a.Progress = 30
	}
	if status == domain.StatusInReview {
		a.SubmittedAt = &at
	}
	store.Put(a)
}

const time24 = 24 * 60 * 60 * 1e9

// TestForbiddenDoesNotChangeData: отказ по роли ничего не меняет и не пишет в журнал.
func TestForbiddenDoesNotChangeData(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	prepare(store, domain.StatusInReview)
	s := sessions(t, app)
	for who, req := range map[string]request{
		"head_a":    jsonReq("POST", "/api/assignments/3/approve", ""),
		"assistant": jsonReq("POST", "/api/assignments/3/return", `{"reason":"x"}`),
		"chief":     jsonReq("POST", "/api/assignments/3/postpone", `{"dueOn":"2026-12-31","reason":"x"}`),
	} {
		if rec := req.send(app, s[who]); rec.Code != http.StatusForbidden || errorCode(t, rec) != "forbidden" {
			t.Errorf("%s: %d %s", who, rec.Code, rec.Body)
		}
	}
	if a := store.Items[3]; a.Status != domain.StatusInReview || len(store.Events(3)) != 0 {
		t.Errorf("данные изменились: %+v, события %v", a, store.Actions(3))
	}
}

func TestErrorCodes(t *testing.T) {
	cases := []struct {
		name   string
		status domain.Status
		who    string
		req    request
		code   int
		reason string
	}{
		{"подтвердить не сданное", domain.StatusInProgress, "chief", jsonReq("POST", "/api/assignments/3/approve", ""), 409, "invalid_transition"},
		{"принять второй раз", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/accept", ""), 409, "invalid_transition"},
		{"прогресс до принятия", domain.StatusNew, "head_a", jsonReq("POST", "/api/assignments/3/progress", `{"progress":10}`), 409, "accept_first"},
		{"прогресс 100", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/progress", `{"progress":100}`), 422, "progress_out_of_range"},
		{"сдача без текста", domain.StatusInProgress, "head_a", formReq("/api/assignments/3/submit", "  ", "", ""), 422, "note_required"},
		{"возврат без причины", domain.StatusInReview, "chief", jsonReq("POST", "/api/assignments/3/return", `{"reason":""}`), 422, "reason_required"},
		{"перенос без причины", domain.StatusInProgress, "assistant", jsonReq("POST", "/api/assignments/3/postpone", `{"dueOn":"2026-12-31","reason":""}`), 422, "reason_required"},
		{"перенос в прошлое", domain.StatusInProgress, "assistant", jsonReq("POST", "/api/assignments/3/postpone", `{"dueOn":"2026-12-01","reason":"x"}`), 422, "due_in_past"},
		{"плохой файл", domain.StatusInProgress, "head_a", formReq("/api/assignments/3/submit", "x", "tool.exe", "MZ"), 422, "file_type_not_allowed"},
		{".exe под видом .pdf", domain.StatusInProgress, "head_a", formReq("/api/assignments/3/submit", "x", "акт.pdf", "MZ\x90\x00\x03"), 422, "file_content_mismatch"},
		{"файл больше предела", domain.StatusInProgress, "head_a", formReq("/api/assignments/3/submit", "x", "big.zip", "PK\x03\x04"+strings.Repeat("0", service.MaxFileSize)), 413, "file_too_large"},
		{"тело больше предела", domain.StatusInProgress, "head_a", formReq("/api/assignments/3/submit", "x", "big.zip", "PK\x03\x04"+strings.Repeat("0", service.MaxFileSize+(2<<20))), 413, "file_too_large"},
		{"создание без сути", domain.StatusNew, "assistant", jsonReq("POST", "/api/assignments", `{"title":"","assigneeId":4,"givenById":1,"dueOn":"2026-12-30"}`), 422, "title_required"},
		{"создание: начальник отдела не из списка", domain.StatusNew, "assistant", jsonReq("POST", "/api/assignments", `{"title":"Суть","assigneeId":2,"givenById":1,"dueOn":"2026-12-30"}`), 422, "assignee_invalid"},
		{"битый JSON", domain.StatusNew, "assistant", jsonReq("POST", "/api/assignments", `{"title":`), 400, "bad_request"},
		{"прогресс строкой", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/progress", `{"progress":"много"}`), 422, "progress_invalid"},
		{"прогресс числом в строке", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/progress", `{"progress":"40"}`), 422, "progress_invalid"},
		{"прогресс дробью", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/progress", `{"progress":4.5}`), 422, "progress_invalid"},
		{"прогресс null", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/progress", `{"progress":null}`), 422, "progress_invalid"},
		{"прогресса нет", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/progress", `{}`), 422, "progress_invalid"},
		{"JSON не тем типом", domain.StatusInProgress, "assistant", jsonReq("POST", "/api/assignments/3/postpone", `{"dueOn":20261231,"reason":"x"}`), 400, "bad_request"},
		{"не JSON", domain.StatusNew, "assistant", request{method: "POST", path: "/api/assignments", contentType: "text/plain", body: []byte(`{}`)}, 415, "bad_content_type"},
		{"сдача не формой", domain.StatusInProgress, "head_a", jsonReq("POST", "/api/assignments/3/submit", `{"note":"x"}`), 415, "bad_content_type"},
		{"нет такого поручения", domain.StatusNew, "chief", jsonReq("GET", "/api/assignments/999", ""), 404, "not_found"},
		{"номер не число", domain.StatusNew, "chief", jsonReq("GET", "/api/assignments/abc", ""), 404, "not_found"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, store := newAppWithStore(t, newUsers(), false)
			prepare(store, c.status)
			rec := c.req.send(app, loginAs(t, app, c.who))
			if rec.Code != c.code || errorCode(t, rec) != c.reason {
				t.Errorf("код %d, %s; ожидалось %d, %s", rec.Code, rec.Body, c.code, c.reason)
			}
			if len(store.Events(3)) != 0 || store.Items[3].Status != c.status {
				t.Errorf("ошибка оставила следы: %v", store.Actions(3))
			}
		})
	}
}

func TestUploadAndDownload(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	prepare(store, domain.StatusInProgress)
	s := sessions(t, app)

	rec := formReq("/api/assignments/3/submit", "Акт во вложении", "Акт приёмки.pdf", "%PDF-DATA").send(app, s["head_a"])
	if rec.Code != http.StatusNoContent {
		t.Fatalf("сдача: %d %s", rec.Code, rec.Body)
	}

	var d models.AssignmentDetail
	rec = jsonReq("GET", "/api/assignments/3", "").send(app, s["chief"])
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || len(d.Submissions) != 1 || d.Submissions[0].FileName != "Акт приёмки.pdf" {
		t.Fatalf("карточка: %v %s", err, rec.Body)
	}
	if d.Status != domain.StatusInReview || len(d.Allowed) != 2 {
		t.Errorf("статус и действия начальника: %s %v", d.Status, d.Allowed)
	}

	url := fmt.Sprintf("/api/assignments/3/submissions/%d/file", d.Submissions[0].ID)
	for _, who := range []string{"chief", "assistant", "head_a"} {
		rec := jsonReq("GET", url, "").send(app, s[who])
		if rec.Code != 200 || rec.Body.String() != "%PDF-DATA" {
			t.Errorf("%s: %d %q", who, rec.Code, rec.Body)
		}
		h := rec.Header()
		if h.Get("Content-Type") != "application/octet-stream" || h.Get("X-Content-Type-Options") != "nosniff" ||
			!strings.HasPrefix(h.Get("Content-Disposition"), "attachment;") || !strings.Contains(h.Get("Content-Disposition"), "utf-8''") {
			t.Errorf("%s: заголовки %v", who, h)
		}
	}
	if rec := jsonReq("GET", url, "").send(app, s["head_b"]); rec.Code != 404 {
		t.Errorf("чужой исполнитель: %d", rec.Code)
	}
	if rec := jsonReq("GET", url, "").send(app, s["аноним"]); rec.Code != 401 {
		t.Errorf("аноним: %d", rec.Code)
	}
	if rec := jsonReq("GET", "/api/assignments/3/submissions/99/file", "").send(app, s["chief"]); rec.Code != 404 {
		t.Errorf("нет такой сдачи: %d", rec.Code)
	}
}

// После каждого действия начальник сразу видит новые цифры на дашборде.
func TestDashboardReflectsActions(t *testing.T) {
	app, _ := newAppWithStore(t, newUsers(), false)
	s := sessions(t, app)
	segments := func() map[domain.Bucket]int {
		var d models.Dashboard
		rec := jsonReq("GET", "/api/dashboard", "").send(app, s["chief"])
		if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
			t.Fatalf("%v: %s", err, rec.Body)
		}
		return d.Segments
	}
	if got := segments(); got[domain.BucketNew] != 2 {
		t.Fatalf("исходно: %v", got)
	}
	steps := []struct {
		who    string
		req    request
		bucket domain.Bucket
	}{
		{"head_a", jsonReq("POST", "/api/assignments/3/accept", ""), domain.BucketInProgress},
		{"head_a", formReq("/api/assignments/3/submit", "Готово", "", ""), domain.BucketInReview},
		{"chief", jsonReq("POST", "/api/assignments/3/return", `{"reason":"Доработать"}`), domain.BucketInProgress},
		{"head_a", formReq("/api/assignments/3/submit", "Доработано", "", ""), domain.BucketInReview},
		{"chief", jsonReq("POST", "/api/assignments/3/approve", ""), domain.BucketDone},
	}
	for _, st := range steps {
		if rec := st.req.send(app, s[st.who]); rec.Code != http.StatusNoContent {
			t.Fatalf("%s %s: %d %s", st.who, st.req.path, rec.Code, rec.Body)
		}
		if got := segments(); got[st.bucket] != 1 || got[domain.BucketNew] != 1 {
			t.Errorf("после %s: %v", st.req.path, got)
		}
	}
}

// Новое поручение видит только назначенный исполнитель; номер выдаётся автоматически.
func TestCreatedAssignmentReachesOnlyItsExecutor(t *testing.T) {
	app, _ := newAppWithStore(t, newUsers(), false)
	s := sessions(t, app)
	rec := jsonReq("POST", "/api/assignments", `{"title":"Проверить связь","assigneeId":4,"givenById":1,"dueOn":"2026-12-30"}`).send(app, s["assistant"])
	var created struct {
		ID     int
		Number string
	}
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &created) != nil || created.ID == 0 {
		t.Fatalf("создание: %d %s", rec.Code, rec.Body)
	}
	// ответ несёт номер: по нему окно пишет «Поручение ПР-… создано»
	if !strings.HasPrefix(created.Number, "ПР-") {
		t.Errorf("номер в ответе: %q", created.Number)
	}
	titles := func(who string) []string {
		var out struct {
			Items []models.AssignmentView `json:"items"`
		}
		rec := jsonReq("GET", "/api/my/assignments", "").send(app, s[who])
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		var res []string
		for _, a := range out.Items {
			res = append(res, a.Title)
		}
		return res
	}
	if got := titles("head_b"); len(got) != 2 {
		t.Errorf("head_b видит %v", got)
	}
	if got := titles("head_a"); len(got) != 1 || got[0] == "Проверить связь" {
		t.Errorf("head_a видит %v", got)
	}
	var d models.AssignmentDetail
	rec = jsonReq("GET", fmt.Sprintf("/api/assignments/%d", created.ID), "").send(app, s["head_b"])
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || d.Number != "ПР-2026-001" || d.Status != domain.StatusNew || d.Progress != 0 {
		t.Errorf("карточка: %v %+v", err, d)
	}
}
