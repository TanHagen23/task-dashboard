package domain

import (
	"testing"
	"time"
)

func TestDeadlineOf(t *testing.T) {
	today := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	day := func(n int) time.Time { return today.AddDate(0, 0, n) }
	cases := []struct {
		name   string
		status Status
		due    time.Time
		want   Deadline
		ok     bool
	}{
		{"просрочено на 5 дней", StatusInProgress, day(-5), Deadline{DeadlineOverdue, 5}, true},
		{"просрочено вчера", StatusNew, day(-1), Deadline{DeadlineOverdue, 1}, true},
		{"на проверке тоже просрочено", StatusInReview, day(-2), Deadline{DeadlineOverdue, 2}, true},
		{"сегодня", StatusInProgress, today, Deadline{DeadlineToday, 0}, true},
		{"завтра", StatusNew, day(1), Deadline{DeadlineSoon, 1}, true},
		{"через 3 дня", StatusInProgress, day(3), Deadline{DeadlineSoon, 3}, true},
		{"через 4 дня — без метки", StatusInProgress, day(4), Deadline{}, false},
		{"исполнено с прошедшим сроком — без метки", StatusDone, day(-5), Deadline{}, false},
		{"исполнено сегодня — без метки", StatusDone, today, Deadline{}, false},
		// через границу месяца и года счёт идёт по календарю
		{"через новый год", StatusInProgress, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), Deadline{}, false},
	}
	for _, c := range cases {
		got, ok := DeadlineOf(c.status, c.due, today)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %+v %v, ожидалось %+v %v", c.name, got, ok, c.want, c.ok)
		}
	}
	late := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	if got, ok := DeadlineOf(StatusNew, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), late); !ok || got != (Deadline{DeadlineSoon, 2}) {
		t.Errorf("30.12 → 01.01: %+v %v", got, ok)
	}
}
