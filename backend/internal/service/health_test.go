package service

import (
	"context"
	"errors"
	"testing"

	"taskdashboard/internal/models"
)

type fakeRepo struct {
	pingErr    error
	version    string
	versionErr error
}

func (f fakeRepo) Ping(context.Context) error                    { return f.pingErr }
func (f fakeRepo) SchemaVersion(context.Context) (string, error) { return f.version, f.versionErr }

func TestHealthCheck(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name string
		repo fakeRepo
		want models.Health
	}{
		{"всё в порядке", fakeRepo{version: "0001_init"},
			models.Health{Status: "ok", DB: "ok", Migration: "0001_init"}},
		{"миграции не применены", fakeRepo{},
			models.Health{Status: "ok", DB: "ok", Migration: ""}},
		{"БД не отвечает", fakeRepo{pingErr: boom, version: "0001_init"},
			models.Health{Status: "degraded", DB: "error"}},
		{"не удалось прочитать версию схемы", fakeRepo{versionErr: boom},
			models.Health{Status: "degraded", DB: "error"}},
	}
	for _, c := range cases {
		if got := NewHealthService(c.repo).Check(context.Background()); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
