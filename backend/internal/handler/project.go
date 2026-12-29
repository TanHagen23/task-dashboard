package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
	"taskdashboard/internal/service"
)

type projectService interface {
	List(ctx context.Context, actor models.User) ([]models.ProjectView, error)
	Detail(ctx context.Context, actor models.User, id int) (models.ProjectDetail, error)
	Create(ctx context.Context, actor models.User, in service.ProjectInput) (int, error)
	Update(ctx context.Context, actor models.User, id int, in service.ProjectInput) error
}

// ProjectHandler — /api/projects: список, карточка, создание и правка.
type ProjectHandler struct{ svc projectService }

func NewProjectHandler(svc projectService) *ProjectHandler { return &ProjectHandler{svc: svc} }

type projectList struct {
	Items []models.ProjectView `json:"items"`
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	withUser(w, r, func(u models.User) (any, error) {
		items, err := h.svc.List(r.Context(), u)
		return projectList{items}, err
	})
}

func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	withUser(w, r, func(u models.User) (any, error) { return h.svc.Detail(r.Context(), u, id) })
}

// projectBody — тело создания и правки. Процент приходит сырым значением: в int отсутствующее поле и null
// молча стали бы нулём.
type projectBody struct {
	Name          string          `json:"name"`
	Partner       string          `json:"partner"`
	Contract      string          `json:"contract"`
	ContractUntil string          `json:"contractUntil"`
	Stage         string          `json:"stage"`
	DepartmentID  int             `json:"departmentId"`
	Status        string          `json:"status"`
	Progress      json.RawMessage `json:"progress"`
	StartOn       string          `json:"startOn"`
	EndOn         string          `json:"endOn"`
	Description   string          `json:"description"`
}

func (b projectBody) input() (service.ProjectInput, error) {
	progress, err := strconv.Atoi(strings.TrimSpace(string(b.Progress))) // только целое число: не "40", не 4.5, не null
	if err != nil {
		return service.ProjectInput{}, models.ErrProjectProgressInvalid
	}
	return service.ProjectInput{
		Name: b.Name, Partner: b.Partner, Contract: b.Contract, ContractUntil: b.ContractUntil, Stage: b.Stage, DepartmentID: b.DepartmentID,
		Status: b.Status, Progress: progress, StartOn: b.StartOn, EndOn: b.EndOn, Description: b.Description,
	}, nil
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	var body projectBody
	if !decodeJSON(w, r, &body) {
		return
	}
	in, err := body.input()
	if err != nil {
		fail(w, r, err)
		return
	}
	id, err := h.svc.Create(r.Context(), user, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]int{"id": id})
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body projectBody
	if !decodeJSON(w, r, &body) {
		return
	}
	in, err := body.input()
	if err != nil {
		fail(w, r, err)
		return
	}
	if err := h.svc.Update(r.Context(), user, id, in); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
