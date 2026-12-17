// Package middleware проверяет сессию и роль до того, как запрос дойдёт до обработчика.
package middleware

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
)

// SessionCookie — имя httpOnly-cookie с токеном.
const SessionCookie = "td_session"

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (models.User, error)
}

type userKey struct{}

// UserFrom возвращает пользователя, которого положил RequireAuth.
func UserFrom(ctx context.Context) (models.User, bool) {
	u, ok := ctx.Value(userKey{}).(models.User)
	return u, ok
}

// RequireAuth пропускает только с действующей сессией, иначе 401.
func RequireAuth(auth Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookie)
		if err != nil {
			respond.Error(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		user, err := auth.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, models.ErrUnauthenticated) {
			respond.Error(w, http.StatusUnauthorized, "unauthenticated")
			return
		}
		if err != nil {
			respond.Internal(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

// RequireRole пропускает только перечисленные роли: без сессии 401, с чужой ролью 403.
func RequireRole(auth Authenticator, next http.Handler, allowed ...domain.Role) http.Handler {
	return RequireAuth(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := UserFrom(r.Context())
		if !ok || !slices.Contains(allowed, user.Role) {
			respond.Error(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	}))
}
