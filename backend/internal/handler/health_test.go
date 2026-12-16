package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"taskdashboard/internal/models"
)

type fakeHealthService struct{ result models.Health }

func (f fakeHealthService) Check(context.Context) models.Health { return f.result }

func TestHealthGet(t *testing.T) {
	cases := []struct {
		name     string
		result   models.Health
		wantCode int
		wantBody string
	}{
		{"ok", models.Health{Status: "ok", DB: "ok", Migration: "0001_init"}, http.StatusOK,
			`{"status":"ok","db":"ok","migration":"0001_init"}`},
		{"degraded", models.Health{Status: "degraded", DB: "error"}, http.StatusServiceUnavailable,
			`{"status":"degraded","db":"error","migration":""}`},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		NewHealthHandler(fakeHealthService{c.result}).Get(rec, httptest.NewRequest(http.MethodGet, "/api/healthz", nil))

		if rec.Code != c.wantCode {
			t.Errorf("%s: код %d, ожидался %d", c.name, rec.Code, c.wantCode)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != c.wantBody {
			t.Errorf("%s: тело %s, ожидалось %s", c.name, got, c.wantBody)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", c.name, ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("%s: Cache-Control %q", c.name, cc)
		}
	}
}
