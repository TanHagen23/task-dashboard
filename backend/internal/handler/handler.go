// Package handler — HTTP-обработчики. Разбирают запрос, вызывают service, пишут ответ.
package handler

// Handlers собирает все обработчики для router.
type Handlers struct {
	Health        *HealthHandler
	Auth          *AuthHandler
	Assignments   *AssignmentHandler
	Dashboard     *DashboardHandler
	Journal       *JournalHandler
	Departments   *DepartmentHandler
	Projects      *ProjectHandler
	Notifications *NotificationHandler
	Users         *UserHandler
}
