package domain

import (
	"testing"
	"time"
)

var today = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

func day(n int) time.Time { return today.AddDate(0, 0, n) }

func TestIsOverdue(t *testing.T) {
	cases := []struct {
		name string
		s    Status
		due  time.Time
		want bool
	}{
		{"срок сегодня — ещё не просрочено", StatusInProgress, day(0), false},
		{"срок вчера", StatusInProgress, day(-1), true},
		{"срок завтра", StatusNew, day(1), false},
		{"новое с прошедшим сроком", StatusNew, day(-3), true},
		{"на проверке с прошедшим сроком", StatusInReview, day(-1), true},
		{"выполненное не просрочено никогда", StatusDone, day(-30), false},
	}
	for _, c := range cases {
		if got := IsOverdue(c.s, c.due, today); got != c.want {
			t.Errorf("%s: IsOverdue = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBucketOf(t *testing.T) {
	cases := []struct {
		name string
		s    Status
		due  time.Time
		want Bucket
	}{
		{"done выше всего", StatusDone, day(-5), BucketDone},
		{"на проверке выше просрочки", StatusInReview, day(-5), BucketInReview},
		{"просрочено в работе", StatusInProgress, day(-1), BucketOverdue},
		{"просрочено, не принято", StatusNew, day(-1), BucketOverdue},
		{"новое в срок", StatusNew, day(3), BucketNew},
		{"в работе в срок", StatusInProgress, day(0), BucketInProgress},
	}
	for _, c := range cases {
		if got := BucketOf(c.s, c.due, today); got != c.want {
			t.Errorf("%s: BucketOf = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCanTransition(t *testing.T) {
	allowed := [][2]Status{
		{StatusNew, StatusInProgress},
		{StatusNew, StatusInReview},
		{StatusInProgress, StatusInReview},
		{StatusInReview, StatusDone},
		{StatusInReview, StatusInProgress},
	}
	ok := map[[2]Status]bool{}
	for _, a := range allowed {
		ok[a] = true
	}
	all := []Status{StatusNew, StatusInProgress, StatusInReview, StatusDone}
	for _, from := range all {
		for _, to := range all {
			if got := CanTransition(from, to); got != ok[[2]Status{from, to}] {
				t.Errorf("CanTransition(%s→%s) = %v", from, to, got)
			}
		}
	}
}

func TestProgressAllowed(t *testing.T) {
	cases := []struct {
		s    Status
		p    int
		want bool
	}{
		{StatusNew, 0, true}, {StatusNew, 10, false},
		{StatusInProgress, 0, true}, {StatusInProgress, 99, true}, {StatusInProgress, 100, false},
		{StatusInReview, 99, true}, {StatusInReview, 100, false},
		{StatusDone, 100, true}, {StatusDone, 99, false},
		{StatusInProgress, -1, false},
	}
	for _, c := range cases {
		if got := ProgressAllowed(c.s, c.p); got != c.want {
			t.Errorf("ProgressAllowed(%s, %d) = %v, want %v", c.s, c.p, got, c.want)
		}
	}
}

func TestWeekIndex(t *testing.T) {
	today := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		days int
		week int
		ok   bool
	}{
		{-1, 0, false}, {0, 0, true}, {6, 0, true}, {7, 1, true}, {20, 2, true}, {27, 3, true}, {28, 0, false},
	}
	for _, c := range cases {
		week, ok := WeekIndex(today.AddDate(0, 0, c.days), today)
		if week != c.week || ok != c.ok {
			t.Errorf("срок через %d дн.: (%d, %v), ожидалось (%d, %v)", c.days, week, ok, c.week, c.ok)
		}
	}
}
