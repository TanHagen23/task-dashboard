// Package respond пишет JSON-ответы. Общий для handler и middleware.
package respond

import (
	"encoding/json"
	"log"
	"net/http"
)

func JSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// Error отдаёт машинный код ошибки. Тексты для пользователя живут в словаре фронта.
func Error(w http.ResponseWriter, code int, reason string) {
	JSON(w, code, map[string]string{"error": reason})
}

// Internal прячет подробности от клиента и пишет их в лог.
func Internal(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	Error(w, http.StatusInternalServerError, "internal")
}
