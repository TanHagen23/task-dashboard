// Package router связывает URL с обработчиками.
package router

import (
	"net/http"

	"taskdashboard/internal/handler"
)

func New(h handler.Handlers) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", h.Health.Get)
	return mux
}
