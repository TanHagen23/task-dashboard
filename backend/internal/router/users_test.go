package router

// «Пользователи» через настоящие router, middleware, handler и service; вход тоже по хранилищу в памяти,
// поэтому видно, что созданный пользователь входит, а отключённый нет.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
	"taskdashboard/internal/handler"
	"taskdashboard/internal/models"
	"taskdashboard/internal/service"
	"taskdashboard/internal/testsupport"
)

// newAdminApp: chief 1, assistant 2, head_a 3 (Отдел А, номер 1, у него открытое поручение 3), head_b 4 (Отдел Б),
// admin 5 и admin2 6. Пустой «Отдел без начальника» — номер 100.
func newAdminApp(t *testing.T) (http.Handler, *testsupport.MemRepo, *testsupport.MemUsers) {
	t.Helper()
	store := newStore()
	store.EmptyDepartments = []string{"Отдел без начальника"}
	mem := testsupport.NewMemUsers(store)
	for _, u := range []models.UserRecord{
		{ID: 1, Login: "chief", FullName: "Начальник", Role: domain.RoleChief},
		{ID: 2, Login: "assistant", FullName: "Помощник", Role: domain.RoleAssistant},
		{ID: 3, Login: "head_a", FullName: "Исполнитель А", Role: domain.RoleExecutor, DepartmentID: 1, Department: "Отдел А"},
		{ID: 4, Login: "head_b", FullName: "Исполнитель Б", Role: domain.RoleExecutor, DepartmentID: 2, Department: "Отдел Б"},
		{ID: 5, Login: "admin", FullName: "Администратор системы", Role: domain.RoleAdmin},
		{ID: 6, Login: "admin2", FullName: "Второй администратор", Role: domain.RoleAdmin},
	} {
		mem.Add(u, password)
	}
	auth, err := service.NewAuthService(mem, secret, 3_600_000_000_000, clock.Fixed(now))
	if err != nil {
		t.Fatal(err)
	}
	app := New(handler.Handlers{
		Health:        handler.NewHealthHandler(okHealth{}),
		Auth:          handler.NewAuthHandler(auth, handler.AuthOptions{SessionTTL: 3_600_000_000_000}),
		Assignments:   handler.NewAssignmentHandler(service.NewAssignmentService(store, testsupport.NewMemFiles(), clock.Fixed(now))),
		Dashboard:     handler.NewDashboardHandler(service.NewDashboardService(store, clock.Fixed(now))),
		Journal:       handler.NewJournalHandler(service.NewJournalService(store, clock.Fixed(now))),
		Departments:   handler.NewDepartmentHandler(service.NewDepartmentService(store, clock.Fixed(now))),
		Projects:      handler.NewProjectHandler(service.NewProjectService(store, clock.Fixed(now))),
		Notifications: handler.NewNotificationHandler(service.NewNotificationService(store, clock.Fixed(now))),
		Users:         handler.NewUserHandler(service.NewUserService(mem, clock.Fixed(now))),
	}, auth)
	return app, store, mem
}

func send(t *testing.T, app http.Handler, who *http.Cookie, method, path, body string) (int, string) {
	t.Helper()
	rec := jsonReq(method, path, body).send(app, who)
	return rec.Code, rec.Body.String()
}

// wantError проверяет код ответа и машинный код ошибки.
func wantError(t *testing.T, label string, code int, body string, status int, reason string) {
	t.Helper()
	var out struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal([]byte(body), &out)
	if code != status || out.Error != reason {
		t.Errorf("%s: код %d %q, ожидалось %d %q", label, code, out.Error, status, reason)
	}
}

const validUser = `{"fullName":"Иван Петров","login":"ivan_p","password":"s3cret-pass","role":"assistant"}`

// Права: все ручки «Пользователей» только у администратора; ему закрыто всё остальное.
func TestUsersAccessMatrix(t *testing.T) {
	const ok, created, nocontent, unauth, forbidden = 200, 201, 204, 401, 403
	cases := []struct {
		name string
		req  request
		want map[string]int
	}{
		{"список", jsonReq("GET", "/api/users", ""), map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": forbidden, "admin": ok}},
		{"карточка", jsonReq("GET", "/api/users/3", ""), map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": forbidden, "admin": ok}},
		{"создать", jsonReq("POST", "/api/users", validUser), map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": forbidden, "admin": created}},
		{"изменить", jsonReq("PUT", "/api/users/2", `{"fullName":"Новое имя","role":"assistant"}`), map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": forbidden, "admin": nocontent}},
		{"сбросить пароль", jsonReq("POST", "/api/users/2/password", `{"password":"another-pass"}`), map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": forbidden, "admin": nocontent}},
		{"отключить", jsonReq("POST", "/api/users/2/disable", ""), map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": forbidden, "admin": nocontent}},
		{"включить", jsonReq("POST", "/api/users/2/enable", ""), map[string]int{"аноним": unauth, "chief": forbidden, "assistant": forbidden, "head_a": forbidden, "admin": 409}}, // уже активен
	}
	for _, c := range cases {
		for who, want := range c.want {
			t.Run(c.name+"/"+who, func(t *testing.T) {
				app, _, _ := newAdminApp(t)
				if rec := c.req.send(app, loginAs(t, app, who)); rec.Code != want {
					t.Errorf("код %d, ожидался %d (%s)", rec.Code, want, rec.Body)
				}
			})
		}
	}
}

// Администратор не видит ни поручения, ни проекты, ни дашборд, ни журнал, ни отделы, ни колокольчик, ни архив.
func TestAdminHasNoAccessToBusinessData(t *testing.T) {
	app, store, _ := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	for _, req := range []request{
		jsonReq("GET", "/api/assignments", ""), jsonReq("GET", "/api/assignments/3", ""), jsonReq("GET", "/api/assignments/archive", ""),
		jsonReq("GET", "/api/assignments/filters", ""), jsonReq("GET", "/api/assignments/options", ""),
		jsonReq("GET", "/api/my/assignments", ""), jsonReq("GET", "/api/dashboard", ""), jsonReq("GET", "/api/activity", ""),
		jsonReq("GET", "/api/departments", ""), jsonReq("GET", "/api/projects", ""), jsonReq("GET", "/api/projects/1", ""),
		jsonReq("GET", "/api/notifications", ""),
		jsonReq("POST", "/api/assignments", `{"title":"Суть","assigneeId":3,"givenById":1,"dueOn":"2026-12-30"}`),
		jsonReq("POST", "/api/assignments/3/accept", ""), jsonReq("POST", "/api/assignments/3/approve", ""),
		jsonReq("POST", "/api/projects", `{}`),
	} {
		if rec := req.send(app, admin); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: код %d, ожидался 403", req.method, req.path, rec.Code)
		}
	}
	if len(store.Events(3)) != 0 || store.Items[3].Status != domain.StatusNew {
		t.Errorf("запрещённые запросы что-то изменили: %+v", store.Items[3])
	}
}

// Созданный пользователь входит с заданным паролем; пароль нигде не виден: ни в ответах, ни в журнале, в базе только хеш.
func TestCreateUserAndLogin(t *testing.T) {
	app, store, mem := newAdminApp(t)
	admin := loginAs(t, app, "admin")

	code, body := send(t, app, admin, "POST", "/api/users", validUser)
	if code != http.StatusCreated {
		t.Fatalf("создание: %d %s", code, body)
	}
	id := decodeStr[struct {
		ID int `json:"id"`
	}](t, body).ID
	rec, ok := mem.Get(id)
	if !ok || rec.Login != "ivan_p" || rec.Role != domain.RoleAssistant || !rec.Active {
		t.Fatalf("запись: %+v", rec)
	}

	// хранится хеш, а не пароль
	hash := mem.Hash(id)
	if hash == "s3cret-pass" || !strings.HasPrefix(hash, "$2") || bcrypt.CompareHashAndPassword([]byte(hash), []byte("s3cret-pass")) != nil {
		t.Errorf("пароль хранится не хешем: %q", hash)
	}

	// вход новым пользователем, в том числе с логином другим регистром
	for _, login := range []string{"ivan_p", "IVAN_P"} {
		rec := do(app, http.MethodPost, "/api/auth/login", `{"login":"`+login+`","password":"s3cret-pass"}`, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("вход %s: %d %s", login, rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "s3cret-pass") || strings.Contains(rec.Body.String(), "$2") {
			t.Errorf("ответ входа выдаёт пароль или хеш: %s", rec.Body)
		}
	}

	// ни один ответ админки и ни одна запись журнала пароль и хеш не содержат
	for _, path := range []string{"/api/users", fmt.Sprintf("/api/users/%d", id)} {
		_, out := send(t, app, admin, "GET", path, "")
		if strings.Contains(out, "s3cret-pass") || strings.Contains(out, "$2a$") || strings.Contains(out, `"password"`) || strings.Contains(out, `"passwordHash"`) {
			t.Errorf("%s выдаёт пароль или хеш: %s", path, out)
		}
	}
	logged := store.LogOf("user", id)
	if len(logged) != 1 || logged[0].Action != domain.ActionUserCreated || logged[0].ActorID != 5 {
		t.Fatalf("журнал: %+v", logged)
	}
	raw, _ := json.Marshal(logged[0].Details)
	if strings.Contains(string(raw), "s3cret") || strings.Contains(string(raw), "$2") {
		t.Errorf("в журнале пароль или хеш: %s", raw)
	}
}

// Логин уникален без учёта регистра, в том числе среди уже существующих.
func TestUserLoginUnique(t *testing.T) {
	app, _, _ := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	if code, body := send(t, app, admin, "POST", "/api/users", validUser); code != http.StatusCreated {
		t.Fatalf("первый: %d %s", code, body)
	}
	for _, login := range []string{"ivan_p", "IVAN_P", "Ivan_P", "chief", "CHIEF", " Admin "} {
		in := strings.Replace(validUser, "ivan_p", login, 1)
		code, body := send(t, app, admin, "POST", "/api/users", in)
		wantError(t, "логин "+login, code, body, http.StatusConflict, "user_login_taken")
	}
}

func TestUserValidation(t *testing.T) {
	app, _, mem := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	user := func(name, login, pass, role string, dept int) string {
		b, _ := json.Marshal(map[string]any{"fullName": name, "login": login, "password": pass, "role": role, "departmentId": dept})
		return string(b)
	}
	cases := []struct {
		name, body string
		status     int
		reason     string
	}{
		{"без ФИО", user("  ", "new_user", "12345678", "chief", 0), 422, "user_name_required"},
		{"ФИО длиннее 100", user(strings.Repeat("я", 101), "new_user", "12345678", "chief", 0), 422, "user_name_too_long"},
		{"без логина", user("Имя", "", "12345678", "chief", 0), 422, "user_login_required"},
		{"логин кириллицей", user("Имя", "иван", "12345678", "chief", 0), 422, "user_login_invalid"},
		{"логин с пробелом", user("Имя", "new user", "12345678", "chief", 0), 422, "user_login_invalid"},
		{"логин с дефисом", user("Имя", "new-user", "12345678", "chief", 0), 422, "user_login_invalid"},
		{"логин короче трёх", user("Имя", "ab", "12345678", "chief", 0), 422, "user_login_invalid"},
		{"логин длиннее 32", user("Имя", strings.Repeat("a", 33), "12345678", "chief", 0), 422, "user_login_invalid"},
		{"пароль 7 знаков", user("Имя", "new_user", "1234567", "chief", 0), 422, "user_password_too_short"},
		{"пустой пароль", user("Имя", "new_user", "", "chief", 0), 422, "user_password_too_short"},
		{"пароль длиннее 72 байт", user("Имя", "new_user", strings.Repeat("a", 73), "chief", 0), 422, "user_password_too_long"},
		{"неизвестная роль", user("Имя", "new_user", "12345678", "boss", 0), 422, "user_role_invalid"},
		{"роль не указана", user("Имя", "new_user", "12345678", "", 0), 422, "user_role_invalid"},
		{"начальник отдела без отдела", user("Имя", "new_user", "12345678", "executor", 0), 422, "user_department_required"},
		{"нет такого отдела", user("Имя", "new_user", "12345678", "executor", 999), 422, "user_department_invalid"},
		{"отдел у помощника", user("Имя", "new_user", "12345678", "assistant", 100), 422, "user_department_not_allowed"},
		{"в отделе уже есть начальник", user("Имя", "new_user", "12345678", "executor", 1), 409, "user_department_taken"},
		{"битый JSON", `{"fullName":`, 400, "bad_request"},
	}
	for _, c := range cases {
		code, body := send(t, app, admin, "POST", "/api/users", c.body)
		wantError(t, c.name, code, body, c.status, c.reason)
	}
	if all, _ := mem.Users(t.Context()); len(all) != 6 {
		t.Errorf("отказы создали пользователей: %d", len(all))
	}
	// пароль ровно 8 знаков и начальник отдела в пустом отделе — принимаются
	if code, body := send(t, app, admin, "POST", "/api/users", user("Имя Отчество Фамилия", "Head_New", "12345678", "executor", 100)); code != http.StatusCreated {
		t.Errorf("начальник пустого отдела: %d %s", code, body)
	}
}

// Отключённый не входит (понятный код), старая сессия перестаёт работать сразу, записи остаются; после включения всё как было.
func TestDisabledUserCannotLogin(t *testing.T) {
	app, store, mem := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	session := loginAs(t, app, "assistant")
	if code, _ := send(t, app, session, "GET", "/api/assignments", ""); code != 200 {
		t.Fatalf("до отключения: %d", code)
	}
	if code, body := send(t, app, admin, "POST", "/api/users/2/disable", ""); code != 204 {
		t.Fatalf("отключение: %d %s", code, body)
	}

	login := func(login, pass string) (int, string) {
		rec := do(app, http.MethodPost, "/api/auth/login", `{"login":"`+login+`","password":"`+pass+`"}`, nil)
		return rec.Code, rec.Body.String()
	}
	code, body := login("assistant", password)
	wantError(t, "вход отключённого", code, body, http.StatusForbidden, "account_disabled")
	// неверный пароль отключённого не отличить от неверного пароля любого другого: отключение не выдаётся перебором
	code, body = login("assistant", "wrong-password")
	wantError(t, "неверный пароль отключённого", code, body, http.StatusUnauthorized, "invalid_credentials")
	// действующая сессия умерла сразу
	if code, _ := send(t, app, session, "GET", "/api/assignments", ""); code != http.StatusUnauthorized {
		t.Errorf("сессия отключённого: %d, ожидался 401", code)
	}
	// записи на месте: пользователь не удалён, в журнале есть «отключён»
	rec, ok := mem.Get(2)
	if !ok || rec.Active || rec.DisabledAt == nil {
		t.Errorf("запись после отключения: %+v", rec)
	}
	if got := store.LogOf("user", 2); len(got) != 1 || got[0].Action != domain.ActionUserDisabled {
		t.Errorf("журнал: %+v", got)
	}
	// повторное отключение — отказ, а не вторая запись
	code, body = send(t, app, admin, "POST", "/api/users/2/disable", "")
	wantError(t, "повторное отключение", code, body, http.StatusConflict, "user_already_disabled")

	if code, body := send(t, app, admin, "POST", "/api/users/2/enable", ""); code != 204 {
		t.Fatalf("включение: %d %s", code, body)
	}
	if code, body := login("assistant", password); code != http.StatusOK {
		t.Errorf("вход после включения: %d %s", code, body)
	}
	if got := store.LogOf("user", 2); len(got) != 2 || got[1].Action != domain.ActionUserEnabled {
		t.Errorf("журнал: %+v", got)
	}
}

// Себя не отключить и не лишить роли; кнопки «Отключить» у себя нет.
func TestAdminCannotHurtSelf(t *testing.T) {
	app, _, mem := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	code, body := send(t, app, admin, "POST", "/api/users/5/disable", "")
	wantError(t, "отключить себя", code, body, http.StatusConflict, "user_self_disable")
	code, body = send(t, app, admin, "PUT", "/api/users/5", `{"fullName":"Администратор системы","role":"chief"}`)
	wantError(t, "сменить себе роль", code, body, http.StatusConflict, "user_self_role")
	if rec, _ := mem.Get(5); rec.Role != domain.RoleAdmin || !rec.Active {
		t.Errorf("запись изменилась: %+v", rec)
	}
	// своё имя править можно
	if code, body := send(t, app, admin, "PUT", "/api/users/5", `{"fullName":"Главный администратор","role":"admin"}`); code != 204 {
		t.Errorf("правка имени: %d %s", code, body)
	}

	_, out := send(t, app, admin, "GET", "/api/users", "")
	list := decodeStr[models.UserList](t, out)
	for _, u := range list.Items {
		has := func(c domain.Command) bool {
			for _, a := range u.Allowed {
				if a == c {
					return true
				}
			}
			return false
		}
		if !has(domain.CommandUserEdit) || !has(domain.CommandUserResetPassword) {
			t.Errorf("%s: нет «Изменить»/«Сбросить пароль»: %v", u.Login, u.Allowed)
		}
		if (u.ID == 5) == has(domain.CommandUserDisable) {
			t.Errorf("%s: «Отключить» в списке действий неверно: %v", u.Login, u.Allowed)
		}
	}
}

// Последний активный администратор: его не отключить и не лишить роли. Самого себя блокирует другое правило,
// поэтому «последний» проверяется так, как он возникает на деле: запрос пришёл от администратора, которого к этому
// моменту уже отключили (старая сессия, параллельный запрос).
func TestLastAdminProtected(t *testing.T) {
	_, store, mem := newAdminApp(t)
	svc := service.NewUserService(mem, clock.Fixed(now))
	ctx := t.Context()
	admin2 := models.User{ID: 6, Role: domain.RoleAdmin}
	admin1 := models.User{ID: 5, Role: domain.RoleAdmin}

	if err := svc.Disable(ctx, admin1, 6); err != nil { // админ 5 отключает админа 6: оба были активны
		t.Fatalf("отключение второго администратора: %v", err)
	}
	// остался один активный (5); запрос от уже отключённого 6 не должен оставить систему без администратора
	if err := svc.Disable(ctx, admin2, 5); !isRule(err, models.ErrUserLastAdmin) {
		t.Errorf("отключение последнего: %v", err)
	}
	if err := svc.Update(ctx, admin2, 5, service.UserEditInput{FullName: "Администратор системы", Role: "chief"}); !isRule(err, models.ErrUserLastAdmin) {
		t.Errorf("лишение последнего роли: %v", err)
	}
	if rec, _ := mem.Get(5); rec.Role != domain.RoleAdmin || !rec.Active {
		t.Errorf("последний администратор изменился: %+v", rec)
	}
	if got := store.LogOf("user", 5); len(got) != 0 {
		t.Errorf("отказ записан в журнал: %+v", got)
	}
	// отключённого администратора можно понизить: активных от этого не убывает
	if err := svc.Update(ctx, admin1, 6, service.UserEditInput{FullName: "Второй администратор", Role: "assistant"}); err != nil {
		t.Errorf("понижение отключённого администратора: %v", err)
	}
	// а включённого второго снова можно отключить: тогда последним остаётся первый
	if err := svc.Enable(ctx, admin1, 6); err != nil {
		t.Errorf("включение: %v", err)
	}
}

// Два администратора отключают друг друга одновременно: ровно один запрос проходит, один активный остаётся.
func TestLastAdminSurvivesConcurrentDisable(t *testing.T) {
	_, _, mem := newAdminApp(t)
	svc := service.NewUserService(mem, clock.Fixed(now))
	a, b := models.User{ID: 5, Role: domain.RoleAdmin}, models.User{ID: 6, Role: domain.RoleAdmin}
	var wg sync.WaitGroup
	var errs [2]error
	wg.Add(2)
	go func() { defer wg.Done(); errs[0] = svc.Disable(t.Context(), a, 6) }()
	go func() { defer wg.Done(); errs[1] = svc.Disable(t.Context(), b, 5) }()
	wg.Wait()
	ok := 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case !isRule(err, models.ErrUserLastAdmin):
			t.Errorf("неожиданная ошибка: %v", err)
		}
	}
	active := 0
	for _, id := range []int{5, 6} {
		if rec, _ := mem.Get(id); rec.Active {
			active++
		}
	}
	if ok != 1 || active != 1 {
		t.Errorf("успешных отключений %d, активных администраторов %d: нужно по одному", ok, active)
	}
}

// Начальника отдела с незавершёнными поручениями нельзя ни отключить, ни понизить, ни перевести в другой отдел.
func TestExecutorWithOpenAssignmentsProtected(t *testing.T) {
	app, store, mem := newAdminApp(t)
	admin := loginAs(t, app, "admin")

	code, body := send(t, app, admin, "POST", "/api/users/3/disable", "")
	wantError(t, "отключить", code, body, http.StatusConflict, "user_has_open_assignments")
	code, body = send(t, app, admin, "PUT", "/api/users/3", `{"fullName":"Исполнитель А","role":"assistant"}`)
	wantError(t, "понизить", code, body, http.StatusConflict, "user_has_open_assignments")
	code, body = send(t, app, admin, "PUT", "/api/users/3", `{"fullName":"Исполнитель А","role":"executor","departmentId":100}`)
	wantError(t, "перевести в другой отдел", code, body, http.StatusConflict, "user_has_open_assignments")
	if rec, _ := mem.Get(3); !rec.Active || rec.Role != domain.RoleExecutor || rec.DepartmentID != 1 {
		t.Errorf("запись изменилась: %+v", rec)
	}
	if len(store.LogOf("user", 3)) != 0 {
		t.Errorf("отказы попали в журнал")
	}
	// имя править можно: поручения от этого не страдают
	if code, body := send(t, app, admin, "PUT", "/api/users/3", `{"fullName":"Исполнитель А (новое имя)","role":"executor","departmentId":1}`); code != 204 {
		t.Errorf("правка имени: %d %s", code, body)
	}

	// поручение исполнено — теперь можно
	a := store.Items[3]
	a.Status = domain.StatusDone
	store.Put(a)
	if code, body := send(t, app, admin, "PUT", "/api/users/3", `{"fullName":"Исполнитель А","role":"assistant"}`); code != 204 {
		t.Errorf("понижение после исполнения: %d %s", code, body)
	}
	if rec, _ := mem.Get(3); rec.Role != domain.RoleAssistant || rec.DepartmentID != 0 {
		t.Errorf("после понижения: %+v", rec)
	}
	// отдел освободился: в него можно назначить другого начальника
	in := `{"fullName":"Новый начальник","login":"new_head","password":"12345678","role":"executor","departmentId":1}`
	if code, body := send(t, app, admin, "POST", "/api/users", in); code != http.StatusCreated {
		t.Errorf("новый начальник освободившегося отдела: %d %s", code, body)
	}
}

func TestDisableExecutorAfterWork(t *testing.T) {
	app, store, _ := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	a := store.Items[4]
	a.Status = domain.StatusDone
	store.Put(a)
	if code, body := send(t, app, admin, "POST", "/api/users/4/disable", ""); code != 204 {
		t.Fatalf("отключение: %d %s", code, body)
	}
	// его исполненное поручение осталось на месте и читается
	if store.Items[4].AssigneeID != 4 {
		t.Errorf("поручение потеряло исполнителя: %+v", store.Items[4])
	}
	chief := loginAs(t, app, "chief")
	if code, body := send(t, app, chief, "GET", "/api/assignments/4", ""); code != 200 {
		t.Errorf("карточка поручения отключённого: %d %s", code, body)
	}
}

// Сброс пароля: старый не подходит, новый подходит, пароль нигде не виден, есть запись в журнале без пароля.
func TestResetPassword(t *testing.T) {
	app, store, mem := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	before := mem.Hash(2)

	code, body := send(t, app, admin, "POST", "/api/users/2/password", `{"password":"short"}`)
	wantError(t, "короткий пароль", code, body, http.StatusUnprocessableEntity, "user_password_too_short")
	if mem.Hash(2) != before {
		t.Error("отказ изменил пароль")
	}
	if code, body := send(t, app, admin, "POST", "/api/users/2/password", `{"password":"brand-new-pass"}`); code != 204 || body != "" {
		t.Fatalf("сброс: %d %q", code, body)
	}
	if mem.Hash(2) == before || mem.Hash(2) == "brand-new-pass" {
		t.Errorf("хеш: %q", mem.Hash(2))
	}
	if rec := do(app, http.MethodPost, "/api/auth/login", `{"login":"assistant","password":"`+password+`"}`, nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("старый пароль: %d", rec.Code)
	}
	if rec := do(app, http.MethodPost, "/api/auth/login", `{"login":"assistant","password":"brand-new-pass"}`, nil); rec.Code != http.StatusOK {
		t.Errorf("новый пароль: %d %s", rec.Code, rec.Body)
	}
	got := store.LogOf("user", 2)
	if len(got) != 1 || got[0].Action != domain.ActionUserPasswordReset || len(got[0].Details) != 0 {
		t.Errorf("журнал: %+v", got)
	}
	if code, body := send(t, app, admin, "POST", "/api/users/999/password", `{"password":"brand-new-pass"}`); code != 404 {
		t.Errorf("нет такого пользователя: %d %s", code, body)
	}
}

// История пользователя на его странице; правка пишет «было → стало»; пустая правка — отказ.
func TestUserDetailAndHistory(t *testing.T) {
	app, _, _ := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	code, body := send(t, app, admin, "PUT", "/api/users/2", `{"fullName":"Помощник","role":"assistant"}`)
	wantError(t, "без изменений", code, body, http.StatusUnprocessableEntity, "user_no_changes")
	if code, body := send(t, app, admin, "PUT", "/api/users/2", `{"fullName":"  Помощник   Главный ","role":"chief"}`); code != 204 {
		t.Fatalf("правка: %d %s", code, body)
	}
	send(t, app, admin, "POST", "/api/users/2/password", `{"password":"brand-new-pass"}`)
	send(t, app, admin, "POST", "/api/users/2/disable", "")

	code, body = send(t, app, admin, "GET", "/api/users/2", "")
	if code != 200 {
		t.Fatalf("карточка: %d %s", code, body)
	}
	d := decodeStr[models.UserDetail](t, body)
	if d.FullName != "Помощник Главный" || d.Role != "chief" || d.Active || d.DisabledAt == "" {
		t.Errorf("поля: %+v", d.UserView)
	}
	var actions []string
	for _, e := range d.History {
		actions = append(actions, e.Action)
	}
	if strings.Join(actions, ",") != "user_updated,user_password_reset,user_disabled" {
		t.Errorf("история: %v", actions)
	}
	changes, _ := json.Marshal(d.History[0].Details["changes"])
	if !strings.Contains(string(changes), `"field":"fullName"`) || !strings.Contains(string(changes), `"to":"Помощник Главный"`) ||
		!strings.Contains(string(changes), `"field":"role"`) || !strings.Contains(string(changes), `"from":"assistant"`) {
		t.Errorf("изменения: %s", changes)
	}
	if strings.Contains(body, "brand-new-pass") || strings.Contains(body, `"password"`) {
		t.Errorf("карточка выдаёт пароль: %s", body)
	}
	if code, _ := send(t, app, admin, "GET", "/api/users/999", ""); code != 404 {
		t.Errorf("нет такого: %d", code)
	}
	if code, _ := send(t, app, admin, "GET", "/api/users/abc", ""); code != 404 {
		t.Errorf("не число: %d", code)
	}
}

// Начальник и помощник видят действия над пользователями в журнале как обычно (без ссылки), администратор журнал не открывает.
func TestJournalShowsUserActions(t *testing.T) {
	app, _, _ := newAdminApp(t)
	admin := loginAs(t, app, "admin")
	sessions := map[string]*http.Cookie{"chief": loginAs(t, app, "chief"), "assistant": loginAs(t, app, "assistant")}
	send(t, app, admin, "POST", "/api/users", validUser)
	send(t, app, admin, "POST", "/api/users/6/disable", "")

	for _, who := range []string{"chief", "assistant"} {
		code, body := send(t, app, sessions[who], "GET", "/api/activity?action=user_created", "")
		if code != 200 {
			t.Fatalf("%s: %d %s", who, code, body)
		}
		page := decodeStr[models.ActivityPage](t, body)
		if page.Total != 1 || page.Items[0].UserName != "Иван Петров" || page.Items[0].Actor != "user-5" {
			t.Errorf("%s: %+v", who, page.Items)
		}
		if page.Items[0].AssignmentID != 0 || page.Items[0].ProjectID != 0 {
			t.Errorf("запись о пользователе привязана к поручению или проекту: %+v", page.Items[0])
		}
		if !strings.Contains(strings.Join(page.Actions, ","), "user_disabled") {
			t.Errorf("в фильтре нет действий над пользователями: %v", page.Actions)
		}
		// поиск по имени пользователя находит и «создан», и «отключён» (второй администратор)
		_, body = send(t, app, sessions[who], "GET", "/api/activity?q=%D0%B2%D1%82%D0%BE%D1%80%D0%BE%D0%B9", "")
		if p := decodeStr[models.ActivityPage](t, body); p.Total != 1 || p.Items[0].Action != "user_disabled" {
			t.Errorf("%s: поиск по имени: %+v", who, p.Items)
		}
		if strings.Contains(body, "s3cret-pass") {
			t.Errorf("журнал выдаёт пароль")
		}
	}
	if code, _ := send(t, app, admin, "GET", "/api/activity", ""); code != http.StatusForbidden {
		t.Errorf("журнал администратору: %d", code)
	}
}

// Отключённым поручения не дают, но в фильтрах списков они остаются (их старые поручения никуда не делись).
func TestDisabledNotOfferedForAssignments(t *testing.T) {
	app, store := newAppWithStore(t, newUsers(), false)
	store.ExecutorsOf[0].Disabled = true // head_a (3)
	assistant := loginAs(t, app, "assistant")

	_, body := send(t, app, assistant, "GET", "/api/assignments/options", "")
	opts := decodeStr[models.AssignmentOptions](t, body)
	if len(opts.Executors) != 1 || opts.Executors[0].ID != 4 {
		t.Errorf("исполнители в форме: %+v", opts.Executors)
	}
	code, body := send(t, app, assistant, "POST", "/api/assignments", `{"title":"Суть","assigneeId":3,"givenById":1,"dueOn":"2026-12-30"}`)
	wantError(t, "поручение отключённому", code, body, http.StatusUnprocessableEntity, "assignee_invalid")
	_, body = send(t, app, assistant, "GET", "/api/assignments/filters", "")
	if f := decodeStr[models.ListFilters](t, body); len(f.Assignees) != 2 {
		t.Errorf("исполнители в фильтре: %+v", f.Assignees)
	}
}

func decodeStr[T any](t *testing.T, s string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("ответ не разобрать: %v: %s", err, s)
	}
	return v
}

func isRule(err error, want *models.RuleError) bool {
	r, ok := err.(*models.RuleError)
	return ok && r.Code == want.Code
}
