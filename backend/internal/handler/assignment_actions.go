package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"taskdashboard/internal/middleware"
	"taskdashboard/internal/models"
	"taskdashboard/internal/respond"
	"taskdashboard/internal/service"
)

// actor берёт пользователя из сессии. Роль уже проверил middleware, а то, что поручение его,
// проверяет сервис: ни роль, ни исполнитель в запросе не передаются.
func actor(w http.ResponseWriter, r *http.Request) (models.User, bool) {
	user, ok := middleware.UserFrom(r.Context())
	if !ok {
		respond.Error(w, http.StatusUnauthorized, "unauthenticated")
	}
	return user, ok
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	id, err := strconv.Atoi(r.PathValue(name))
	if err != nil || id <= 0 {
		respond.Error(w, http.StatusNotFound, "not_found")
		return 0, false
	}
	return id, true
}

func (h *AssignmentHandler) Detail(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	d, err := h.svc.Detail(r.Context(), user, id)
	if err != nil {
		fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, d)
}

func (h *AssignmentHandler) Options(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	o, err := h.svc.Options(r.Context(), user)
	if err != nil {
		fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, o)
}

func (h *AssignmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	var body struct {
		Title      string `json:"title"`
		AssigneeID int    `json:"assigneeId"`
		GivenByID  int    `json:"givenById"`
		DueOn      string `json:"dueOn"`
		ProjectID  *int   `json:"projectId"` // необязательно: null или без поля — без проекта
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	created, err := h.svc.Create(r.Context(), user, service.CreateInput{
		Title: body.Title, AssigneeID: body.AssigneeID, GivenByID: body.GivenByID, DueOn: body.DueOn, ProjectID: body.ProjectID,
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	// запись уже сделана: ответ строится из результата Create, повторное чтение не нужно и сбоить не может.
	// Номер нужен окну для сообщения «Поручение ПР-2026-016 создано».
	respond.JSON(w, http.StatusCreated, map[string]any{"id": created.ID, "number": created.Number})
}

// act оборачивает действия без тела запроса: принять, подтвердить, в архив и из архива.
func (h *AssignmentHandler) act(run func(r *http.Request, user models.User, id int) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := actor(w, r)
		if !ok {
			return
		}
		id, ok := pathID(w, r, "id")
		if !ok {
			return
		}
		if err := run(r, user, id); err != nil {
			fail(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *AssignmentHandler) Accept() http.HandlerFunc {
	return h.act(func(r *http.Request, u models.User, id int) error { return h.svc.Accept(r.Context(), u, id) })
}

func (h *AssignmentHandler) Approve() http.HandlerFunc {
	return h.act(func(r *http.Request, u models.User, id int) error { return h.svc.Approve(r.Context(), u, id) })
}

func (h *AssignmentHandler) Archive() http.HandlerFunc {
	return h.act(func(r *http.Request, u models.User, id int) error { return h.svc.Archive(r.Context(), u, id) })
}

func (h *AssignmentHandler) Unarchive() http.HandlerFunc {
	return h.act(func(r *http.Request, u models.User, id int) error { return h.svc.Unarchive(r.Context(), u, id) })
}

func (h *AssignmentHandler) Progress(w http.ResponseWriter, r *http.Request) {
	// Сырое значение, а не int: в int отсутствующее поле и null молча стали бы нулём.
	var body struct {
		Progress json.RawMessage `json:"progress"`
	}
	h.withJSON(w, r, &body, func(u models.User, id int) error {
		progress, err := strconv.Atoi(string(body.Progress)) // только целое число: не "40", не 4.5, не null
		if err != nil {
			return models.ErrProgressInvalid
		}
		return h.svc.SetProgress(r.Context(), u, id, progress)
	})
}

func (h *AssignmentHandler) Return(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Reason string `json:"reason"`
	}
	h.withJSON(w, r, &body, func(u models.User, id int) error {
		return h.svc.Return(r.Context(), u, id, body.Reason)
	})
}

func (h *AssignmentHandler) Postpone(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DueOn  string `json:"dueOn"`
		Reason string `json:"reason"`
	}
	h.withJSON(w, r, &body, func(u models.User, id int) error {
		return h.svc.Postpone(r.Context(), u, id, body.DueOn, body.Reason)
	})
}

// Project — POST /api/assignments/{id}/project {"projectId": 3} или {"projectId": null} (снять проект).
// Поле обязательно: пустое тело не должно молча снимать проект.
func (h *AssignmentHandler) Project(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProjectID json.RawMessage `json:"projectId"`
	}
	h.withJSON(w, r, &body, func(u models.User, id int) error {
		raw := strings.TrimSpace(string(body.ProjectID))
		if raw == "" {
			return models.ErrProjectInvalid
		}
		if raw == "null" {
			return h.svc.SetProject(r.Context(), u, id, nil)
		}
		projectID, err := strconv.Atoi(raw)
		if err != nil || projectID <= 0 {
			return models.ErrProjectInvalid
		}
		return h.svc.SetProject(r.Context(), u, id, &projectID)
	})
}

func (h *AssignmentHandler) withJSON(w http.ResponseWriter, r *http.Request, body any, run func(models.User, int) error) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if !decodeJSON(w, r, body) {
		return
	}
	if err := run(user, id); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Submit принимает форму multipart: поле note и необязательный файл file.
func (h *AssignmentHandler) Submit(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "multipart/form-data" {
		respond.Error(w, http.StatusUnsupportedMediaType, "bad_content_type")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, service.MaxFileSize+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			fail(w, r, models.ErrFileTooLarge)
		} else {
			respond.Error(w, http.StatusBadRequest, "bad_request")
		}
		return
	}
	defer r.MultipartForm.RemoveAll() //nolint:errcheck

	in := service.SubmitInput{Note: r.FormValue("note")}
	file, header, err := r.FormFile("file")
	switch {
	case err == nil:
		defer file.Close()
		in.File = &service.Upload{Name: header.Filename, Body: file}
	case !errors.Is(err, http.ErrMissingFile):
		respond.Error(w, http.StatusBadRequest, "bad_request")
		return
	}
	if err := h.svc.Submit(r.Context(), user, id, in); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// File отдаёт доказательство только как скачивание, чтобы браузер не исполнял его как страницу.
func (h *AssignmentHandler) File(w http.ResponseWriter, r *http.Request) {
	user, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	submissionID, ok := pathID(w, r, "sid")
	if !ok {
		return
	}
	f, err := h.svc.OpenFile(r.Context(), user, id, submissionID)
	if err != nil {
		fail(w, r, err)
		return
	}
	defer f.Body.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
	if _, err := io.Copy(w, f.Body); err != nil {
		// заголовки уже ушли, статус не поменять: остаётся записать причину в лог
		log.Printf("GET %s: файл отдан не полностью: %v", r.URL.Path, err)
	}
}
