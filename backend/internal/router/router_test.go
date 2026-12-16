package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"taskdashboard/internal/handler"
	"taskdashboard/internal/models"
)

type okHealth struct{}

func (okHealth) Check(context.Context) models.Health {
	return models.Health{Status: models.HealthOK, DB: models.DBOK}
}

func TestRoutes(t *testing.T) {
	h := New(handler.Handlers{Health: handler.NewHealthHandler(okHealth{})})
	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/api/healthz", http.StatusOK},
		{http.MethodPost, "/api/healthz", http.StatusMethodNotAllowed},
		{http.MethodGet, "/api/unknown", http.StatusNotFound},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != c.want {
			t.Errorf("%s %s: код %d, ожидался %d", c.method, c.path, rec.Code, c.want)
		}
	}
}
