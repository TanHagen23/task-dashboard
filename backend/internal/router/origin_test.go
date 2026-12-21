package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"taskdashboard/internal/domain"
)

// Изменяющий запрос с чужой страницы (CSRF) отклоняется до обработчика и ничего не меняет.
// httptest шлёт запросы на Host example.com, это «адрес приложения» в тестах.
func TestCrossOriginRejected(t *testing.T) {
	cases := []struct {
		name    string
		method  string
		headers map[string]string
		code    int
	}{
		{"чужой Origin", "POST", map[string]string{"Origin": "http://evil.example"}, 403},
		{"чужой сайт по Sec-Fetch-Site", "POST", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "http://evil.example"}, 403},
		{"соседний порт того же хоста", "POST", map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "http://example.com:3000"}, 403},
		{"Origin null (песочница, file://)", "POST", map[string]string{"Origin": "null"}, 403},
		{"без заголовков (не браузер)", "POST", nil, 403},
		{"DELETE с чужого Origin", "DELETE", map[string]string{"Origin": "http://evil.example"}, 403},
		{"своя страница: Sec-Fetch-Site", "POST", map[string]string{"Sec-Fetch-Site": "same-origin"}, 204},
		{"своя страница: Origin совпадает с Host", "POST", map[string]string{"Origin": "http://example.com"}, 204},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, store := newAppWithStore(t, newUsers(), false)
			prepare(store, domain.StatusNew)
			cookie := signIn(t, app, "head_a")

			req := httptest.NewRequest(c.method, "/api/assignments/3/accept", nil)
			for k, v := range c.headers {
				req.Header.Set(k, v)
			}
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)

			if rec.Code != c.code {
				t.Fatalf("код %d, %s; ожидалось %d", rec.Code, rec.Body, c.code)
			}
			changed := store.Items[3].Status != domain.StatusNew
			if c.code == 403 && (errorCode(t, rec) != "bad_origin" || changed || len(store.Events(3)) != 0) {
				t.Errorf("отказ должен быть bad_origin и без следов: %s, статус %s", rec.Body, store.Items[3].Status)
			}
			if c.code == 204 && !changed {
				t.Error("запрос со своей страницы не сработал")
			}
		})
	}
}

// Вход с чужой страницы тоже отклоняется (иначе можно незаметно войти под чужим логином),
// а чтение с чужим Origin не трогаем: ответ чужой странице браузер всё равно не отдаст.
func TestCrossOriginLoginAndRead(t *testing.T) {
	app := newApp(t, newUsers(), false)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"login":"chief","password":"`+password+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	if rec.Code != 403 || len(rec.Result().Cookies()) != 0 {
		t.Errorf("вход с чужого Origin: %d, cookie %d", rec.Code, len(rec.Result().Cookies()))
	}

	cookie := signIn(t, app, "chief")
	get := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	get.Header.Set("Origin", "http://evil.example")
	get.AddCookie(cookie)
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, get)
	if rec.Code != 200 {
		t.Errorf("GET не должен проверяться: %d", rec.Code)
	}
}
