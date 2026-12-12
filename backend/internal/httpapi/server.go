// Package httpapi — HTTP-слой. На этапе 0 только проверка живости.
package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"taskdashboard/internal/migrate"
)

type healthResponse struct {
	Status    string `json:"status"`    // ok | degraded
	DB        string `json:"db"`        // ok | error
	Migration string `json:"migration"` // последняя применённая версия
}

func New(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", healthz(pool))
	return mux
}

func healthz(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		resp := healthResponse{Status: "ok", DB: "ok"}
		code := http.StatusOK
		if err := pool.Ping(ctx); err != nil {
			resp.Status, resp.DB, code = "degraded", "error", http.StatusServiceUnavailable
		} else if v, err := migrate.Current(ctx, pool); err != nil {
			resp.Status, resp.DB, code = "degraded", "error", http.StatusServiceUnavailable
		} else {
			resp.Migration = v
		}
		writeJSON(w, code, resp)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
