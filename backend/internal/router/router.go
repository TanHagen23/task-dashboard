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
	// карточка и действия над поручением; роль проверяет middleware, «своё ли поручение» — сервис
	any3 := []domain.Role{domain.RoleChief, domain.RoleAssistant, domain.RoleExecutor}
	assignment := h.Assignments
	mux.Handle("GET /api/assignments/options", middleware.RequireRole(auth, http.HandlerFunc(assignment.Options), domain.RoleAssistant))
	mux.Handle("GET /api/assignments/{id}", middleware.RequireRole(auth, http.HandlerFunc(assignment.Detail), any3...))
	mux.Handle("GET /api/assignments/{id}/submissions/{sid}/file", middleware.RequireRole(auth, http.HandlerFunc(assignment.File), any3...))
	mux.Handle("POST /api/assignments", middleware.RequireRole(auth, http.HandlerFunc(assignment.Create), domain.RoleAssistant))
	mux.Handle("POST /api/assignments/{id}/postpone", middleware.RequireRole(auth, http.HandlerFunc(assignment.Postpone), domain.RoleAssistant))
	mux.Handle("POST /api/assignments/{id}/accept", middleware.RequireRole(auth, assignment.Accept(), domain.RoleExecutor))
	mux.Handle("POST /api/assignments/{id}/progress", middleware.RequireRole(auth, http.HandlerFunc(assignment.Progress), domain.RoleExecutor))
	mux.Handle("POST /api/assignments/{id}/submit", middleware.RequireRole(auth, http.HandlerFunc(assignment.Submit), domain.RoleExecutor))
	mux.Handle("POST /api/assignments/{id}/approve", middleware.RequireRole(auth, assignment.Approve(), domain.RoleChief))
	mux.Handle("POST /api/assignments/{id}/return", middleware.RequireRole(auth, http.HandlerFunc(assignment.Return), domain.RoleChief))

	mux.Handle("GET /api/dashboard", middleware.RequireRole(auth, http.HandlerFunc(h.Dashboard.Get),
		domain.RoleChief))
	mux.Handle("GET /api/my/assignments", middleware.RequireRole(auth, http.HandlerFunc(h.Assignments.Mine),
		domain.RoleExecutor))

	// все изменяющие запросы, включая вход и выход, — только со страницы приложения (CSRF)
	return middleware.SameOrigin(mux)
}
