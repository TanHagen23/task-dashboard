package router

// Проверки ролей идут через настоящие router, middleware, handler и service.
// Подменён только репозиторий, чтобы тесты не требовали БД.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/handler"
	"taskdashboard/internal/middleware"
	"taskdashboard/internal/models"
	"taskdashboard/internal/service"
	"taskdashboard/internal/testsupport"
)

const (
	secret   = "test-secret-test-secret-test-secret"
	password = "correct-password"
)

var now = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

type fakeUsers map[string]models.User

func (f fakeUsers) ByLogin(_ context.Context, login string) (models.Credentials, error) {
	u, ok := f[login]
	if !ok {
		return models.Credentials{}, models.ErrNotFound
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	return models.Credentials{User: u, PasswordHash: string(hash)}, err
}

func (f fakeUsers) ByID(_ context.Context, id int) (models.User, error) {
	for _, u := range f {
		if u.ID == id {
			return u, nil
		}
	}
	return models.User{}, models.ErrNotFound
}

func (f fakeUsers) FirstByRole(_ context.Context, role domain.Role) (models.User, error) {
	for _, u := range f {
		if u.Role == role {
			return u, nil
		}
	}
	return models.User{}, models.ErrNotFound
}

func newUsers() fakeUsers {
	return fakeUsers{
		"chief":     {ID: 1, Login: "chief", Role: domain.RoleChief},
		"assistant": {ID: 2, Login: "assistant", Role: domain.RoleAssistant},
		"head_a":    {ID: 3, Login: "head_a", Role: domain.RoleExecutor},
		"head_b":    {ID: 4, Login: "head_b", Role: domain.RoleExecutor},
		"admin":     {ID: 5, Login: "admin", Role: domain.RoleAdmin}, // только «Пользователи»: ко всему остальному 403
	}
}

// поручение номер N принадлежит пользователю N (3 — head_a, 4 — head_b)
func newStore() *testsupport.MemRepo {
	repo := testsupport.NewMemRepo()
	for _, id := range []int{3, 4} {
		repo.Put(models.Assignment{ID: id, Number: "ДМ-00" + string(rune('0'+id)), Title: "Поручение", AssigneeID: id,
			GivenOn: testsupport.Day(2026, 12, 1), DueOn: testsupport.Day(2026, 12, 30), Status: domain.StatusNew})
	}
	repo.ExecutorsOf = []models.Person{{ID: 3, FullName: "Исполнитель А", Department: "Отдел А"}, {ID: 4, FullName: "Исполнитель Б", Department: "Отдел Б"}}
	repo.ChiefsOf = []models.Person{{ID: 1, FullName: "Начальник"}}
	return repo
}

type okHealth struct{}

func (okHealth) Check(context.Context) models.Health {
	return models.Health{Status: models.HealthOK, DB: models.DBOK}
}

func newApp(t *testing.T, users fakeUsers, devLogin bool) http.Handler {
	t.Helper()
	app, _ := newAppWithStore(t, users, devLogin)
	return app
}

func newAppWithStore(t *testing.T, users fakeUsers, devLogin bool) (http.Handler, *testsupport.MemRepo) {
	t.Helper()
	return buildApp(t, users, newStore(), devLogin)
}

// buildApp собирает приложение: вход идёт по authRepo, а «Пользователи» — по своему хранилищу в памяти
// (для проверки прав его достаточно; сквозные сценарии с входом новых пользователей — newAdminApp).
func buildApp(t *testing.T, authRepo interface {
	ByLogin(ctx context.Context, login string) (models.Credentials, error)
	ByID(ctx context.Context, id int) (models.User, error)
	FirstByRole(ctx context.Context, role domain.Role) (models.User, error)
}, store *testsupport.MemRepo, devLogin bool) (http.Handler, *testsupport.MemRepo) {
	t.Helper()
	auth, err := service.NewAuthService(authRepo, secret, time.Hour, clock.Fixed(now))
	if err != nil {
		t.Fatal(err)
	}
	assignments := service.NewAssignmentService(store, testsupport.NewMemFiles(), clock.Fixed(now))
	return New(handler.Handlers{
		Health:      handler.NewHealthHandler(okHealth{}),
		Auth:        handler.NewAuthHandler(auth, handler.AuthOptions{SessionTTL: time.Hour, DevLogin: devLogin}),
		Assignments: handler.NewAssignmentHandler(assignments),
		Dashboard:   handler.NewDashboardHandler(service.NewDashboardService(store, clock.Fixed(now))),
		Journal:     handler.NewJournalHandler(service.NewJournalService(store, clock.Fixed(now))),
		Departments: handler.NewDepartmentHandler(service.NewDepartmentService(store, clock.Fixed(now))),
		Projects:    handler.NewProjectHandler(service.NewProjectService(store, clock.Fixed(now))),
		Notifications: handler.NewNotificationHandler(
			service.NewNotificationService(store, clock.Fixed(now))),
		Users: handler.NewUserHandler(service.NewUserService(testsupport.NewMemUsers(store), clock.Fixed(now))),
	}, auth), store
}

func do(app http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Sec-Fetch-Site", "same-origin") // запрос со страницы приложения (см. middleware.SameOrigin)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

func signIn(t *testing.T, app http.Handler, login string) *http.Cookie {
	t.Helper()
	rec := do(app, http.MethodPost, "/api/auth/login",
		`{"login":"`+login+`","password":"`+password+`"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("вход %s: код %d, %s", login, rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("вход %s: ожидалась одна cookie, получено %d", login, len(cookies))
	}
	return cookies[0]
}

func TestRoutes(t *testing.T) {
	app := newApp(t, newUsers(), false)
	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/api/healthz", http.StatusOK},
		{http.MethodPost, "/api/healthz", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/unknown", http.StatusNotFound},
	}
	for _, c := range cases {
		if rec := do(app, c.method, c.path, "", nil); rec.Code != c.want {
			t.Errorf("%s %s: код %d, ожидался %d", c.method, c.path, rec.Code, c.want)
		}
	}
}

func TestAccessByRole(t *testing.T) {
	app := newApp(t, newUsers(), false)
	sessions := map[string]*http.Cookie{"аноним": nil}
	for _, login := range []string{"chief", "assistant", "head_a"} {
		sessions[login] = signIn(t, app, login)
	}
	const ok, unauth, forbidden = http.StatusOK, http.StatusUnauthorized, http.StatusForbidden
	want := map[string]map[string]int{
		"/api/auth/me":        {"аноним": unauth, "chief": ok, "assistant": ok, "head_a": ok},
		"/api/assignments":    {"аноним": unauth, "chief": ok, "assistant": ok, "head_a": forbidden},
		"/api/dashboard":      {"аноним": unauth, "chief": ok, "assistant": forbidden, "head_a": forbidden},
		"/api/my/assignments": {"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": ok},
	}
	for path, byWho := range want {
		for who, code := range byWho {
			if rec := do(app, http.MethodGet, path, "", sessions[who]); rec.Code != code {
				t.Errorf("%s → %s: код %d, ожидался %d", who, path, rec.Code, code)
			}
		}
	}
}

func TestExecutorSeesOnlyOwnAssignments(t *testing.T) {
	app := newApp(t, newUsers(), false)
	for login, id := range map[string]int{"head_a": 3, "head_b": 4} {
		// параметр в адресе не должен позволить посмотреть чужое
		rec := do(app, http.MethodGet, "/api/my/assignments?user=1&executor=1", "", signIn(t, app, login))
		var out struct {
			Items []models.AssignmentView `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if len(out.Items) != 1 || out.Items[0].ID != id {
			t.Errorf("%s видит %+v, ожидалось только поручение %d", login, out.Items, id)
		}
	}
}

func TestLogin(t *testing.T) {
	app := newApp(t, newUsers(), false)

	c := signIn(t, app, "chief")
	if c.Name != middleware.SessionCookie || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge != 3600 {
		t.Errorf("cookie настроена неверно: %+v", c)
	}

	// неизвестный логин и неверный пароль отвечают одинаково
	wrong := do(app, http.MethodPost, "/api/auth/login", `{"login":"chief","password":"no"}`, nil)
	unknown := do(app, http.MethodPost, "/api/auth/login", `{"login":"ghost","password":"no"}`, nil)
	for _, rec := range []*httptest.ResponseRecorder{wrong, unknown} {
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "invalid_credentials") {
			t.Errorf("неверный вход: %d %s", rec.Code, rec.Body)
		}
		if len(rec.Result().Cookies()) != 0 {
			t.Error("при неверном входе не должно быть cookie")
		}
	}

	// HTML-форма с чужого сайта не пройдёт
	form := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader("login=chief&password="+password))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form.Header.Set("Sec-Fetch-Site", "same-origin") // проверяем именно тип содержимого
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, form)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("форма: код %d", rec.Code)
	}

	out := do(app, http.MethodPost, "/api/auth/logout", "", c)
	if cs := out.Result().Cookies(); out.Code != http.StatusNoContent || len(cs) != 1 || cs[0].MaxAge >= 0 {
		t.Errorf("выход не стирает cookie: %d %+v", out.Code, cs)
	}
}

func TestRejectedSessions(t *testing.T) {
	sign := func(method jwt.SigningMethod, key any, claims jwt.RegisteredClaims) string {
		s, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	valid := jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}
	expired := jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(now.Add(-time.Second))}
	ghost := jwt.RegisteredClaims{Subject: "99", ExpiresAt: valid.ExpiresAt}

	app := newApp(t, newUsers(), false)
	cases := map[string]string{
		"мусор":                   "not-a-token",
		"чужой секрет":            sign(jwt.SigningMethodHS256, []byte("other-secret-other-secret-other!!"), valid),
		"без подписи (alg=none)":  sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"другой алгоритм":         sign(jwt.SigningMethodHS512, []byte(secret), valid),
		"просрочен":               sign(jwt.SigningMethodHS256, []byte(secret), expired),
		"без срока действия":      sign(jwt.SigningMethodHS256, []byte(secret), jwt.RegisteredClaims{Subject: "1"}),
		"пользователя больше нет": sign(jwt.SigningMethodHS256, []byte(secret), ghost),
	}
	for name, token := range cases {
		rec := do(app, http.MethodGet, "/api/assignments", "", &http.Cookie{Name: middleware.SessionCookie, Value: token})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: код %d, ожидался 401", name, rec.Code)
		}
	}
}

// Роль берётся из БД на каждом запросе, а не из старого токена.
func TestRoleChangeAppliesImmediately(t *testing.T) {
	users := newUsers()
	app := newApp(t, users, false)
	cookie := signIn(t, app, "assistant")

	u := users["assistant"]
	u.Role = domain.RoleExecutor
	users["assistant"] = u

	if rec := do(app, http.MethodGet, "/api/assignments", "", cookie); rec.Code != http.StatusForbidden {
		t.Errorf("после смены роли: код %d, ожидался 403", rec.Code)
	}
}

func TestDevLogin(t *testing.T) {
	off := newApp(t, newUsers(), false)
	if rec := do(off, http.MethodPost, "/api/auth/dev-login", `{"role":"chief"}`, nil); rec.Code != http.StatusNotFound {
		t.Errorf("без APP_ENV=dev быстрый вход должен отсутствовать, код %d", rec.Code)
	}
	if rec := do(off, http.MethodGet, "/api/auth/options", "", nil); !strings.Contains(rec.Body.String(), `"devLogin":false`) {
		t.Errorf("options: %s", rec.Body)
	}

	on := newApp(t, newUsers(), true)
	rec := do(on, http.MethodPost, "/api/auth/dev-login", `{"role":"chief"}`, nil)
	if rec.Code != http.StatusOK || len(rec.Result().Cookies()) != 1 {
		t.Errorf("dev-вход: %d %s", rec.Code, rec.Body)
	}
	if rec := do(on, http.MethodPost, "/api/auth/dev-login", `{"role":"boss"}`, nil); rec.Code != http.StatusBadRequest {
		t.Errorf("неизвестная роль: код %d", rec.Code)
	}
}
