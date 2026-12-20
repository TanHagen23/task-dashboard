// Package router связывает URL с обработчиками и задаёт, какой роли что доступно.
package router

import (
	"net/http"

	"taskdashboard/internal/domain"
	"taskdashboard/internal/handler"
	"taskdashboard/internal/middleware"
)

func New(h handler.Handlers, auth middleware.Authenticator) http.Handler {
	mux := http.NewServeMux()

	// открыто без входа
	mux.HandleFunc("GET /api/healthz", h.Health.Get)
	mux.HandleFunc("GET /api/auth/options", h.Auth.Options)
	mux.HandleFunc("POST /api/auth/login", h.Auth.Login)
	mux.HandleFunc("POST /api/auth/logout", h.Auth.Logout)
	if h.Auth.DevLoginEnabled() {
		mux.HandleFunc("POST /api/auth/dev-login", h.Auth.DevLogin)
	}

	// любой вошедший
	mux.Handle("GET /api/auth/me", middleware.RequireAuth(auth, http.HandlerFunc(h.Auth.Me)))

	// по ролям
	mux.Handle("GET /api/assignments", middleware.RequireRole(auth, http.HandlerFunc(h.Assignments.All),
		domain.RoleChief, domain.RoleAssistant))
	mux.Handle("GET /api/dashboard", middleware.RequireRole(auth, http.HandlerFunc(h.Dashboard.Get),
		domain.RoleChief))
	mux.Handle("GET /api/my/assignments", middleware.RequireRole(auth, http.HandlerFunc(h.Assignments.Mine),
		domain.RoleExecutor))

	return mux
}
