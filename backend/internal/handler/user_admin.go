package handler

import (
	"context"
	"net/http"

	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
	"taskdashboard/internal/service"
)

type userService interface {
	List(ctx context.Context, actor models.User) (models.UserList, error)
	Detail(ctx context.Context, actor models.User, id int) (models.UserDetail, error)
	Create(ctx context.Context, actor models.User, in service.UserInput) (int, error)
	Update(ctx context.Context, actor models.User, id int, in service.UserEditInput) error
	ResetPassword(ctx context.Context, actor models.User, id int, password string) error
	Disable(ctx context.Context, actor models.User, id int) error
	Enable(ctx context.Context, actor models.User, id int) error
}

// UserHandler — /api/users: список, страница пользователя, создание, правка, сброс пароля, отключение и включение.
// Пароль приходит только в теле запроса и в ответах и логах не встречается.
type UserHandler struct{ svc userService }

func NewUserHandler(svc userService) *UserHandler { return &UserHandler{svc: svc} }

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	withUser(w, r, func(u models.User) (any, error) { return h.svc.List(r.Context(), u) })
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	withUser(w, r, func(u models.User) (any, error) { return h.svc.Detail(r.Context(), u, id) })
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	var body struct {
		FullName     string `json:"fullName"`
		Login        string `json:"login"`
		Password     string `json:"password"`
		Role         string `json:"role"`
		DepartmentID int    `json:"departmentId"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	id, err := h.svc.Create(r.Context(), user, service.UserInput{
		FullName: body.FullName, Login: body.Login, Password: body.Password, Role: body.Role, DepartmentID: body.DepartmentID,
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]int{"id": id})
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		FullName     string `json:"fullName"`
		Role         string `json:"role"`
		DepartmentID int    `json:"departmentId"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := h.svc.Update(r.Context(), user, id, service.UserEditInput{
		FullName: body.FullName, Role: body.Role, DepartmentID: body.DepartmentID,
	}); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := h.svc.ResetPassword(r.Context(), user, id, body.Password); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Disable и Enable — действия без тела: окно-подтверждение есть только у отключения, и то на фронте.
func (h *UserHandler) Disable(w http.ResponseWriter, r *http.Request) { h.toggle(w, r, h.svc.Disable) }
func (h *UserHandler) Enable(w http.ResponseWriter, r *http.Request)  { h.toggle(w, r, h.svc.Enable) }

func (h *UserHandler) toggle(w http.ResponseWriter, r *http.Request, do func(context.Context, models.User, int) error) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := do(r.Context(), user, id); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
