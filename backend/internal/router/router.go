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
	mux.Handle("GET /api/assignments", middleware.RequireRole(auth, h.Assignments.All(),
		domain.RoleChief, domain.RoleAssistant))
	mux.Handle("GET /api/assignments/archive", middleware.RequireRole(auth, h.Assignments.Archived(),
		domain.RoleChief, domain.RoleAssistant))
	// карточка и действия над поручением; роль проверяет middleware, «своё ли поручение» — сервис
	any3 := []domain.Role{domain.RoleChief, domain.RoleAssistant, domain.RoleExecutor}
	assignment := h.Assignments
	mux.Handle("GET /api/assignments/filters", middleware.RequireRole(auth, http.HandlerFunc(assignment.Filters), any3...))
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
	mux.Handle("POST /api/assignments/{id}/project", middleware.RequireRole(auth, http.HandlerFunc(assignment.Project), domain.RoleAssistant))
	mux.Handle("POST /api/assignments/{id}/archive", middleware.RequireRole(auth, assignment.Archive(), domain.RoleAssistant))
	mux.Handle("POST /api/assignments/{id}/unarchive", middleware.RequireRole(auth, assignment.Unarchive(), domain.RoleAssistant))

	mux.Handle("GET /api/dashboard", middleware.RequireRole(auth, http.HandlerFunc(h.Dashboard.Get),
		domain.RoleChief))
	mux.Handle("GET /api/my/assignments", middleware.RequireRole(auth, h.Assignments.Mine(),
		domain.RoleExecutor))

	// «Журнал действий» и «Отделы» — только чтение, исполнителю 403; колокольчик — любой роли, по её правилам
	mux.Handle("GET /api/activity", middleware.RequireRole(auth, http.HandlerFunc(h.Journal.Get),
		domain.RoleChief, domain.RoleAssistant))
	mux.Handle("GET /api/departments", middleware.RequireRole(auth, http.HandlerFunc(h.Departments.List),
		domain.RoleChief, domain.RoleAssistant))
	// проекты: читают начальник и помощник, заводит и правит только помощник (остальным 403 до сервиса)
	mux.Handle("GET /api/projects", middleware.RequireRole(auth, http.HandlerFunc(h.Projects.List),
		domain.RoleChief, domain.RoleAssistant))
	mux.Handle("GET /api/projects/{id}", middleware.RequireRole(auth, http.HandlerFunc(h.Projects.Get),
		domain.RoleChief, domain.RoleAssistant))
	mux.Handle("POST /api/projects", middleware.RequireRole(auth, http.HandlerFunc(h.Projects.Create), domain.RoleAssistant))
	mux.Handle("PUT /api/projects/{id}", middleware.RequireRole(auth, http.HandlerFunc(h.Projects.Update), domain.RoleAssistant))
	mux.Handle("GET /api/notifications", middleware.RequireRole(auth, http.HandlerFunc(h.Notifications.Get), any3...))

	// «Пользователи»: только администратор; ему, в свою очередь, закрыты поручения, проекты, дашборд, журнал и колокольчик
	admin := func(fn http.HandlerFunc) http.Handler { return middleware.RequireRole(auth, fn, domain.RoleAdmin) }
	mux.Handle("GET /api/users", admin(h.Users.List))
	mux.Handle("GET /api/users/{id}", admin(h.Users.Get))
	mux.Handle("POST /api/users", admin(h.Users.Create))
	mux.Handle("PUT /api/users/{id}", admin(h.Users.Update))
	mux.Handle("POST /api/users/{id}/password", admin(h.Users.ResetPassword))
	mux.Handle("POST /api/users/{id}/disable", admin(h.Users.Disable))
	mux.Handle("POST /api/users/{id}/enable", admin(h.Users.Enable))

	// все изменяющие запросы, включая вход и выход, — только со страницы приложения (CSRF)
	return middleware.SameOrigin(mux)
}
