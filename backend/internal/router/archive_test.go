package router

// Архив через настоящие router, middleware, handler и service: права по ролям, коды ошибок,
// скрытие из списков и с дашборда, возврат.

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
	"taskdashboard/internal/testsupport"
)

// done ставит поручение 3 в «Исполнено» так, как его хранит БД; archived — ещё и в архив.
func done(store *testsupport.MemRepo, archived bool) {
	a := store.Items[3]
	at := now.Add(-time24)
	a.Status, a.Progress = domain.StatusDone, 100
	a.AcceptedAt, a.SubmittedAt, a.CompletedAt = &at, &at, &at
	if archived {
		a.ArchivedAt, a.ArchivedBy = &at, "user-2"
	}
	store.Put(a)
}

func TestArchiveAccess(t *testing.T) {
	const ok, unauth, forbidden = 204, 401, 403
	cases := []struct {
		name     string
		archived bool
		req      request
		want     map[string]int
	}{
		{"в архив", false, jsonReq("POST", "/api/assignments/3/archive", ""),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": ok, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
		{"из архива", true, jsonReq("POST", "/api/assignments/3/unarchive", ""),
			map[string]int{"аноним": unauth, "chief": forbidden, "assistant": ok, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
		{"список архива", true, jsonReq("GET", "/api/assignments/archive", ""),
			map[string]int{"аноним": unauth, "chief": 200, "assistant": 200, "head_a": forbidden, "head_b": forbidden, "admin": forbidden}},
	}
	for _, c := range cases {
		for who, want := range c.want {
			t.Run(c.name+"/"+who, func(t *testing.T) {
				app, store := newAppWithStore(t, newUsers(), false)
				done(store, c.archived)
				rec := c.req.send(app, loginAs(t, app, who))
				if rec.Code != want {
					t.Errorf("код %d, ожидался %d (%s)", rec.Code, want, rec.Body)
				}
				if want == forbidden && (errorCode(t, rec) != "forbidden" || len(store.Events(3)) != 0) {
					t.Errorf("отказ: %s, журнал %v", rec.Body, store.Actions(3))
				}
			})
		}
	}
}

func TestArchiveErrorCodes(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(*testsupport.MemRepo)
		req    request
		reason string
	}{
		{"в архив не исполненное", func(s *testsupport.MemRepo) { prepare(s, domain.StatusInReview) },
			jsonReq("POST", "/api/assignments/3/archive", ""), "archive_not_done"},
		{"в архив второй раз", func(s *testsupport.MemRepo) { done(s, true) },
			jsonReq("POST", "/api/assignments/3/archive", ""), "archived"},
		{"вернуть не архивное", func(s *testsupport.MemRepo) { done(s, false) },
			jsonReq("POST", "/api/assignments/3/unarchive", ""), "not_archived"},
		{"перенести срок архивного", func(s *testsupport.MemRepo) { done(s, true) },
			jsonReq("POST", "/api/assignments/3/postpone", `{"dueOn":"2026-12-31","reason":"x"}`), "archived"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, store := newAppWithStore(t, newUsers(), false)
			c.setup(store)
			rec := c.req.send(app, loginAs(t, app, "assistant"))
			if rec.Code != http.StatusConflict || errorCode(t, rec) != c.reason {
				t.Errorf("код %d, %s; ожидалось 409, %s", rec.Code, rec.Body, c.reason)
			}
			if len(store.Events(3)) != 0 {
				t.Errorf("отказ оставил записи: %v", store.Actions(3))
			}
		})
	}
}

// Архивное не видно в списках, у исполнителя и на дашборде; карточка открывается; возврат всё восстанавливает.
func TestArchiveHidesEverywhere(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	done(store, false)
	s := sessions(t, app)

	listIDs := func(who, path string) []int {
		t.Helper()
		var out struct {
			Items []models.AssignmentListItem `json:"items"`
		}
		rec := jsonReq("GET", path, "").send(app, s[who])
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != 200 {
			t.Fatalf("%s %s: %d %s", who, path, rec.Code, rec.Body)
		}
		var res []int
		for _, a := range out.Items {
			res = append(res, a.ID)
		}
		return res
	}
	dashboard := func() models.Dashboard {
		t.Helper()
		var d models.Dashboard
		rec := jsonReq("GET", "/api/dashboard", "").send(app, s["chief"])
		if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
			t.Fatalf("%v: %s", err, rec.Body)
		}
		return d
	}
	if d := dashboard(); d.Total != 2 || d.Segments[domain.BucketDone] != 1 {
		t.Fatalf("исходно: %+v", d)
	}

	if rec := jsonReq("POST", "/api/assignments/3/archive", "").send(app, s["assistant"]); rec.Code != http.StatusNoContent {
		t.Fatalf("в архив: %d %s", rec.Code, rec.Body)
	}
	d := dashboard()
	if d.Total != 1 || d.Segments[domain.BucketDone] != 0 || len(d.Items) != 1 || d.Items[0].ID != 4 || len(d.Departments) != 1 {
		t.Errorf("дашборд после архива: %+v", d)
	}
	for _, who := range []string{"chief", "assistant"} {
		if got := listIDs(who, "/api/assignments"); !slices.Equal(got, []int{4}) {
			t.Errorf("%s, список: %v", who, got)
		}
		if got := listIDs(who, "/api/assignments/archive"); !slices.Equal(got, []int{3}) {
			t.Errorf("%s, архив: %v", who, got)
		}
	}
	if got := listIDs("head_a", "/api/my/assignments"); len(got) != 0 {
		t.Errorf("«Мои поручения» head_a: %v", got)
	}
	// карточка по прямой ссылке: с отметкой архива, у помощника только возврат
	var card models.AssignmentDetail
	rec := jsonReq("GET", "/api/assignments/3", "").send(app, s["assistant"])
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil || card.ArchivedAt == "" ||
		!slices.Equal(card.Allowed, []domain.Command{domain.CommandUnarchive}) {
		t.Errorf("карточка: %v %s", err, rec.Body)
	}
	if rec := jsonReq("GET", "/api/assignments/3", "").send(app, s["head_a"]); rec.Code != 200 {
		t.Errorf("исполнитель по прямой ссылке: %d", rec.Code)
	}

	if rec := jsonReq("POST", "/api/assignments/3/unarchive", "").send(app, s["assistant"]); rec.Code != http.StatusNoContent {
		t.Fatalf("из архива: %d %s", rec.Code, rec.Body)
	}
	if d := dashboard(); d.Total != 2 || d.Segments[domain.BucketDone] != 1 {
		t.Errorf("дашборд после возврата: %+v", d)
	}
	if got := listIDs("head_a", "/api/my/assignments"); !slices.Equal(got, []int{3}) {
		t.Errorf("«Мои поручения» после возврата: %v", got)
	}
	if got := store.Actions(3); !slices.Equal(got, []string{domain.ActionAssignmentArchived, domain.ActionAssignmentUnarchived}) {
		t.Errorf("журнал: %v", got)
	}
}
