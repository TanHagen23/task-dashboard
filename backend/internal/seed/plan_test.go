package seed

import (
	"testing"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
)

// Разные дни года и час: план должен быть корректен в любой день запуска.
var runTimes = []time.Time{
	time.Date(2026, 12, 12, 23, 30, 0, 0, clock.Location()),
	time.Date(2026, 12, 31, 8, 5, 0, 0, clock.Location()),
	time.Date(2027, 1, 1, 0, 1, 0, 0, clock.Location()),
	time.Date(2028, 2, 29, 12, 0, 0, 0, clock.Location()),
}

func TestPlanIsConsistent(t *testing.T) {
	for _, now := range runTimes {
		p := Build(now)
		today := clock.Today(clock.Fixed(now))
		seen := map[string]bool{}
		for _, o := range p.Assignments {
			if seen[o.Number] {
				t.Fatalf("дубль номера %s", o.Number)
			}
			seen[o.Number] = true

			if !domain.ProgressAllowed(o.Status, o.Progress) {
				t.Errorf("%s: прогресс %d недопустим для %s", o.Number, o.Progress, o.Status)
			}
			if o.DueOn.Before(o.GivenOn) {
				t.Errorf("%s: срок раньше даты выдачи", o.Number)
			}
			if o.GivenOn.After(today) {
				t.Errorf("%s: выдано в будущем", o.Number)
			}
			if (o.Status != domain.StatusNew) != (o.AcceptedAt != nil) {
				t.Errorf("%s: accepted_at не соответствует статусу %s", o.Number, o.Status)
			}
			if (o.Status == domain.StatusInReview || o.Status == domain.StatusDone) != (o.SubmittedAt != nil) {
				t.Errorf("%s: submitted_at не соответствует статусу %s", o.Number, o.Status)
			}
			if (o.Status == domain.StatusDone) != (o.CompletedAt != nil) {
				t.Errorf("%s: completed_at не соответствует статусу %s", o.Number, o.Status)
			}
			if len(o.Events) == 0 || o.Events[0].Action != domain.ActionAssignmentCreated {
				t.Fatalf("%s: первое событие должно быть «создано»", o.Number)
			}
			for _, e := range o.Events {
				if e.At.After(now) {
					t.Errorf("%s: событие %s из будущего (%s)", o.Number, e.Action, e.At)
				}
				if e.At.Before(o.Events[0].At) {
					t.Errorf("%s: событие %s раньше создания", o.Number, e.Action)
				}
			}
			if o.AcceptedAt != nil && o.SubmittedAt != nil && o.SubmittedAt.Before(*o.AcceptedAt) {
				t.Errorf("%s: сдано раньше принятия", o.Number)
			}
			if o.CompletedAt != nil && o.CompletedAt.Before(*o.SubmittedAt) {
				t.Errorf("%s: подтверждено раньше сдачи", o.Number)
			}
		}
	}
}

// Демо обязано показывать все сегменты дашборда, включая просроченные и «на проверке».
func TestPlanCoversAllBuckets(t *testing.T) {
	now := runTimes[0]
	today := clock.Today(clock.Fixed(now))
	counts := map[domain.Bucket]int{}
	overdueInReview := 0
	for _, o := range Build(now).Assignments {
		counts[domain.BucketOf(o.Status, o.DueOn, today)]++
		if o.Status == domain.StatusInReview && domain.IsOverdue(o.Status, o.DueOn, today) {
			overdueInReview++
		}
	}
	for _, b := range []domain.Bucket{domain.BucketDone, domain.BucketInReview, domain.BucketOverdue, domain.BucketNew, domain.BucketInProgress} {
		if counts[b] == 0 {
			t.Errorf("в демо-данных нет поручений в сегменте %q", b)
		}
	}
	if overdueInReview == 0 {
		t.Error("нет поручения «на проверке» с прошедшим сроком")
	}
}

func TestPlanHasJournalCasesAndEveryExecutorHasAssignments(t *testing.T) {
	p := Build(runTimes[0])
	actions := map[string]bool{}
	perDept := map[int]int{}
	for _, o := range p.Assignments {
		perDept[o.Dept]++
		for _, e := range o.Events {
			actions[e.Action] = true
		}
	}
	for _, a := range []string{
		domain.ActionAssignmentCreated, domain.ActionAssignmentAccepted, domain.ActionAssignmentProgressChanged,
		domain.ActionAssignmentSubmitted, domain.ActionAssignmentApproved, domain.ActionAssignmentReturned, domain.ActionAssignmentDeadlineChanged,
	} {
		if !actions[a] {
			t.Errorf("в журнале демо нет события %s", a)
		}
	}
	for i := range p.Departments {
		if perDept[i] == 0 {
			t.Errorf("у отдела %q нет поручений", p.Departments[i])
		}
	}
}
