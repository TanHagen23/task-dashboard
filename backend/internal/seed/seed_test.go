package seed

import (
	"context"
	"strings"
	"testing"

	"taskdashboard/internal/clock"
)

// Пароль-заглушка из .env.example не должен попасть в базу: отказ до обращения к БД (пул не нужен).
func TestRunRejectsWeakOrPlaceholderPassword(t *testing.T) {
	for _, pw := range []string{"", "short", "CHANGE_ME_MIN_8", "CHANGE_ME_пароль_демо"} {
		_, err := Run(context.Background(), nil, clock.System{}, pw)
		if err == nil || !strings.Contains(err.Error(), "SEED_PASSWORD") {
			t.Errorf("пароль %q принят: %v", pw, err)
		}
	}
}
