package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"taskdashboard/internal/respond"
)

// SameOrigin защищает от подделки запросов (CSRF): изменяющий запрос принимается, только если он
// отправлен со страницы самого приложения. Признаки ставит браузер, чужая страница подделать их не может:
//   - Sec-Fetch-Site: same-origin;
//   - или Origin совпадает с адресом, на который пришёл запрос (Host).
//
// В dev страница открыта на :5173 и ходит в API через прокси Vite. Sec-Fetch-Site браузер считает
// по адресу страницы, поэтому он same-origin. Прокси настроен не менять Host, поэтому Origin тоже совпадает.
// Запрос без обоих заголовков отклоняется: так приходят только не-браузеры (curl, скрипты),
// им нужно поставить заголовок Origin с адресом приложения.
func SameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if changesData(r.Method) && !fromOwnPage(r) {
			respond.Error(w, http.StatusForbidden, "bad_origin")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func changesData(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

func fromOwnPage(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "same-origin" {
		return true
	}
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "null" {
		return false
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}
