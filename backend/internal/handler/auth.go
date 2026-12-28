package handler

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"time"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/middleware"
	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
)

type authService interface {
	Login(ctx context.Context, login, password string) (models.User, string, error)
	LoginAsRole(ctx context.Context, role domain.Role) (models.User, string, error)
}

// AuthOptions — настройки входа из конфигурации.
type AuthOptions struct {
	SessionTTL   time.Duration
	CookieSecure bool
	DevLogin     bool
}

type AuthHandler struct {
	svc  authService
	opts AuthOptions
}

func NewAuthHandler(svc authService, opts AuthOptions) *AuthHandler {
	return &AuthHandler{svc: svc, opts: opts}
}

// DevLoginEnabled решает, регистрировать ли маршрут быстрого входа.
func (h *AuthHandler) DevLoginEnabled() bool { return h.opts.DevLogin }

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.Login == "" || in.Password == "" {
		respond.Error(w, http.StatusBadRequest, "bad_request")
		return
	}
	user, token, err := h.svc.Login(r.Context(), in.Login, in.Password)
	if errors.Is(err, models.ErrInvalidCredentials) {
		respond.Error(w, http.StatusUnauthorized, "invalid_credentials")
		return
	}
	if errors.Is(err, models.ErrAccountDisabled) {
		respond.Error(w, http.StatusForbidden, "account_disabled")
		return
	}
	if err != nil {
		respond.Internal(w, r, err)
		return
	}
	h.setSession(w, token, int(h.opts.SessionTTL.Seconds()))
	respond.JSON(w, http.StatusOK, user)
}

// DevLogin — вход по роли без пароля, только при APP_ENV=dev.
func (h *AuthHandler) DevLogin(w http.ResponseWriter, r *http.Request) {
	if !h.opts.DevLogin {
		http.NotFound(w, r)
		return
	}
	var in struct {
		Role domain.Role `json:"role"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if !in.Role.Valid() {
		respond.Error(w, http.StatusBadRequest, "bad_request")
		return
	}
	user, token, err := h.svc.LoginAsRole(r.Context(), in.Role)
	if errors.Is(err, models.ErrNotFound) {
		respond.Error(w, http.StatusNotFound, "no_such_user")
		return
	}
	if err != nil {
		respond.Internal(w, r, err)
		return
	}
	h.setSession(w, token, int(h.opts.SessionTTL.Seconds()))
	respond.JSON(w, http.StatusOK, user)
}

// Logout стирает cookie. Сессия не обязательна: выйти можно и с просроченной.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.setSession(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

// Me возвращает вошедшего пользователя. Стоит за middleware.RequireAuth.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFrom(r.Context())
	respond.JSON(w, http.StatusOK, user)
}

// Options сообщает странице входа, показывать ли кнопки быстрого входа.
func (h *AuthHandler) Options(w http.ResponseWriter, _ *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]bool{"devLogin": h.opts.DevLogin})
}

func (h *AuthHandler) setSession(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.opts.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
}

// decodeJSON принимает только application/json и тело до 16 КБ. От подделки запросов с чужих
// страниц (CSRF) защищает не он, а middleware.SameOrigin: он стоит перед всеми изменяющими
// запросами, в том числе без тела («Принято», «Подтвердить») и с формой (сдача с файлом).
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
		respond.Error(w, http.StatusUnsupportedMediaType, "bad_content_type")
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(v); err != nil {
		respond.Error(w, http.StatusBadRequest, "bad_request")
		return false
	}
	return true
}
