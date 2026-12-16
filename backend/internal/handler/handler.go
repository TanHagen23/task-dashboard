// Package handler — HTTP-обработчики. Разбирают запрос, вызывают service, пишут ответ.
package handler

import (
	"encoding/json"
	"net/http"
)

// Handlers собирает все обработчики для router.
type Handlers struct {
	Health *HealthHandler
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
