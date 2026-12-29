package seed

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/domain"
)

// Разные дни года и час: план должен быть корректен в любой день запуска.
var runTimes = []time.Time{
	time.Date(2026, 12, 25, 10, 30, 0, 0, clock.Location()),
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
			if strings.HasPrefix(o.Number, "ДМ-") {
				t.Errorf("%s: старый номер демо-набора", o.Number)
			}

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
			if (o.Status == domain.StatusInReview || o.Status == domain.StatusDone) && o.SubmittedAt == nil {
				t.Errorf("%s: нет submitted_at при статусе %s", o.Number, o.Status)
			}
			if (o.Status == domain.StatusDone) != (o.CompletedAt != nil) {
				t.Errorf("%s: completed_at не соответствует статусу %s", o.Number, o.Status)
			}
			if o.ArchivedAt != nil && o.Status != domain.StatusDone {
				t.Errorf("%s: в архиве не исполненное поручение", o.Number)
			}
			if o.Project < -1 || o.Project >= len(p.Projects) {
				t.Errorf("%s: нет проекта %d", o.Number, o.Project)
			}
			if o.Dept < 0 || o.Dept >= len(p.Departments) {
				t.Errorf("%s: нет отдела %d", o.Number, o.Dept)
			}
			if len(o.Events) == 0 || o.Events[0].Action != domain.ActionAssignmentCreated {
				t.Fatalf("%s: первое событие должно быть «создано»", o.Number)
			}
			checkEvents(t, o, now)
		}
		for _, pr := range p.Projects {
			if pr.UpdatedAt.After(now) {
				t.Errorf("проект %q обновлён в будущем", pr.Name)
			}
			if pr.Progress < 0 || pr.Progress > 100 || !domain.ValidProjectStatus(pr.Status) {
				t.Errorf("проект %q: статус %q, процент %d", pr.Name, pr.Status, pr.Progress)
			}
			if pr.Dept < 0 || pr.Dept >= len(p.Departments) || pr.EndOn.Before(pr.StartOn) || pr.Description == "" {
				t.Errorf("проект %q: отдел %d, даты %v — %v, описание %q", pr.Name, pr.Dept, pr.StartOn, pr.EndOn, pr.Description)
			}
			if pr.ContractUntil.IsZero() || pr.ContractUntil.Before(pr.StartOn) {
				t.Errorf("проект %q: срок договора %v не задан или раньше начала", pr.Name, pr.ContractUntil)
			}
			if pr.CreatedAt.After(pr.UpdatedAt) || pr.Events[0].Action != domain.ActionProjectCreated {
				t.Errorf("проект %q: история начинается не с «создан» или создан позже обновления", pr.Name)
			}
		}
	}
}

// Статус поручения должен получаться, если повторить его журнал с начала; время не идёт назад и не из будущего.
func checkEvents(t *testing.T, o AssignmentPlan, now time.Time) {
	t.Helper()
	status, progress := domain.StatusNew, 0
	submissions := 0
	var prev time.Time
	for _, e := range o.Events {
		if e.At.After(now) {
			t.Errorf("%s: событие %s из будущего (%s)", o.Number, e.Action, e.At)
		}
		if e.At.Before(prev) {
			t.Errorf("%s: событие %s раньше предыдущего", o.Number, e.Action)
		}
		prev = e.At
		switch e.Action {
		case domain.ActionAssignmentAccepted:
			status = domain.StatusInProgress
		case domain.ActionAssignmentProgressChanged:
			if e.Details["from"] != progress {
				t.Errorf("%s: прогресс «из» %v, ожидалось %d", o.Number, e.Details["from"], progress)
			}
			progress = e.Details["to"].(int)
		case domain.ActionAssignmentSubmitted:
			if status == domain.StatusInReview {
				t.Errorf("%s: повторная сдача без возврата", o.Number)
			}
			status = domain.StatusInReview
			submissions++
		case domain.ActionAssignmentReturned:
			if status != domain.StatusInReview || strings.TrimSpace(e.Details["reason"].(string)) == "" {
				t.Errorf("%s: возврат не из проверки или без причины", o.Number)
			}
			status = domain.StatusInProgress
		case domain.ActionAssignmentApproved:
			if status != domain.StatusInReview {
				t.Errorf("%s: подтверждено не сданное", o.Number)
			}
			status, progress = domain.StatusDone, 100
		case domain.ActionAssignmentDeadlineChanged:
			if strings.TrimSpace(e.Details["reason"].(string)) == "" || e.Details["to"] != o.DueOn.Format(time.DateOnly) {
				t.Errorf("%s: перенос срока без причины или не на текущий срок", o.Number)
			}
		case domain.ActionAssignmentArchived:
			if status != domain.StatusDone {
				t.Errorf("%s: в архив не исполненное", o.Number)
			}
		}
	}
	if status != o.Status || progress != o.Progress {
		t.Errorf("%s: по журналу %s/%d%%, в поручении %s/%d%%", o.Number, status, progress, o.Status, o.Progress)
	}
	if submissions != len(o.Submissions) {
		t.Errorf("%s: сдач в журнале %d, текстов-доказательств %d", o.Number, submissions, len(o.Submissions))
	}
	if (o.ArchivedAt != nil) != slices.ContainsFunc(o.Events, func(e EventPlan) bool { return e.Action == domain.ActionAssignmentArchived }) {
		t.Errorf("%s: архив и событие «в архив» не совпадают", o.Number)
	}
	for _, s := range o.Submissions {
		if strings.TrimSpace(s.Note) == "" {
			t.Errorf("%s: сдача без текста-доказательства", o.Number)
		}
	}
}

// Набор из задания: 15 поручений, 5 проектов, 40–60 событий, сегменты и случаи журнала.
func TestPlanMatchesDemoBrief(t *testing.T) {
	for _, now := range runTimes {
		p := Build(now)
		today := clock.Today(clock.Fixed(now))
		if len(p.Assignments) != 15 || len(p.Projects) != 5 {
			t.Fatalf("поручений %d, проектов %d", len(p.Assignments), len(p.Projects))
		}
		events, postponed, returned, archived, linked := 0, 0, 0, 0, 0
		counts := map[domain.Bucket]int{}
		for _, o := range p.Assignments {
			events += len(o.Events)
			for _, e := range o.Events {
				switch e.Action {
				case domain.ActionAssignmentDeadlineChanged:
					postponed++
				case domain.ActionAssignmentReturned:
					returned++
				case domain.ActionAssignmentArchived:
					archived++
				}
			}
			if o.Project >= 0 {
				linked++
			}
			if o.ArchivedAt == nil {
				counts[domain.BucketOf(o.Status, o.DueOn, today)]++
			}
		}
		if events < 40 || events > 60 {
			t.Errorf("событий %d, нужно 40–60", events)
		}
		if postponed != 2 || returned != 1 || archived != 1 {
			t.Errorf("переносов %d, возвратов %d, в архив %d; нужно 2, 1, 1", postponed, returned, archived)
		}
		if linked < 8 {
			t.Errorf("к проектам привязано только %d поручений", linked)
		}
		// без архивного: исполнено 3, на проверке 2, просрочено 3, новых 2, в работе 4
		want := map[domain.Bucket]int{
			domain.BucketDone: 3, domain.BucketInReview: 2, domain.BucketOverdue: 3,
			domain.BucketNew: 2, domain.BucketInProgress: 4,
		}
		for b, n := range want {
			if counts[b] != n {
				t.Errorf("сегмент %q: %d, нужно %d", b, counts[b], n)
			}
		}
	}
}

// Диаграммы дашборда не перекошены: сроки открытых поручений разложены по неделям, отделы — от двух до трёх.
func TestPlanDashboardIsBalanced(t *testing.T) {
	for _, now := range runTimes {
		p := Build(now)
		today := clock.Today(clock.Fixed(now))
		weeks := make([]int, domain.DashboardWeeks)
		perDept := map[int]int{}
		statuses := map[string]bool{}
		for _, o := range p.Assignments {
			if o.ArchivedAt != nil {
				continue
			}
			perDept[o.Dept]++
			if w, ok := domain.WeekIndex(o.DueOn, today); ok {
				weeks[w]++
			}
		}
		for w, n := range weeks {
			if n < 2 || n > 3 {
				t.Errorf("неделя %d: %d сроков, нужно 2–3 (%v)", w, n, weeks)
			}
		}
		for i := range p.Departments {
			if n := perDept[i]; n < 2 || n > 3 {
				t.Errorf("у отдела %q %d поручений, нужно 2–3", p.Departments[i], n)
			}
		}
		for _, pr := range p.Projects {
			statuses[pr.Status] = true
		}
		for _, want := range []string{"on_track", "delayed", "at_risk"} {
			if !statuses[want] {
				t.Errorf("среди проектов нет статуса %s, есть %v", want, statuses)
			}
		}
	}
}

// Проект «в задержке» или «в риске» не бывает без проблемного поручения, а «по плану» — без просроченных.
func TestPlanProjectStatusMatchesAssignments(t *testing.T) {
	now := runTimes[0]
	today := clock.Today(clock.Fixed(now))
	p := Build(now)
	overdue := make([]int, len(p.Projects))
	total := make([]int, len(p.Projects))
	for _, o := range p.Assignments {
		if o.Project < 0 {
			continue
		}
		total[o.Project]++
		if domain.IsOverdue(o.Status, o.DueOn, today) {
			overdue[o.Project]++
		}
	}
	for i, pr := range p.Projects {
		if total[i] == 0 {
			t.Errorf("у проекта %q нет поручений", pr.Name)
		}
		if pr.Status == "on_track" && overdue[i] > 0 {
			t.Errorf("проект %q «по плану», но у него просроченных: %d", pr.Name, overdue[i])
		}
	}
}

func TestPlanHasJournalCasesAndEveryExecutorHasAssignments(t *testing.T) {
	p := Build(runTimes[0])
	actions := map[string]bool{}
	actors := map[Actor]bool{}
	perDept := map[int]int{}
	for _, o := range p.Assignments {
		perDept[o.Dept]++
		for _, e := range o.Events {
			actions[e.Action] = true
			actors[e.Actor] = true
		}
	}
	for _, a := range []string{
		domain.ActionAssignmentCreated, domain.ActionAssignmentAccepted, domain.ActionAssignmentProgressChanged,
		domain.ActionAssignmentSubmitted, domain.ActionAssignmentApproved, domain.ActionAssignmentReturned,
		domain.ActionAssignmentDeadlineChanged, domain.ActionAssignmentArchived,
	} {
		if !actions[a] {
			t.Errorf("в журнале демо нет события %s", a)
		}
	}
	if len(actors) != 3 {
		t.Errorf("в журнале должны быть все три автора, есть %v", actors)
	}
	for i := range p.Departments {
		if perDept[i] == 0 {
			t.Errorf("у отдела %q нет поручений", p.Departments[i])
		}
	}
}

// «Последнее обновление» проекта берётся из журнала: у каждого проекта есть запись «изменён», она совпадает с UpdatedAt
// и сдвигается вместе с днём запуска (дат числами нет).
func TestPlanProjectLastUpdateIsRelativeToLaunchDay(t *testing.T) {
	launch := func(now time.Time) []time.Time {
		var last []time.Time
		for _, pr := range Build(now).Projects {
			e := pr.Events[len(pr.Events)-1]
			if e.Action != domain.ActionProjectUpdated || !e.At.Equal(pr.UpdatedAt) {
				t.Fatalf("проект %q: последнее событие %q в %v, а UpdatedAt %v", pr.Name, e.Action, e.At, pr.UpdatedAt)
			}
			last = append(last, e.At)
		}
		return last
	}
	a := launch(time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC))
	b := launch(time.Date(2027, 3, 1, 17, 0, 0, 0, time.UTC))
	shift := b[0].Sub(a[0])
	for i := range a {
		if b[i].Sub(a[i]) != shift {
			t.Errorf("проект %d: дата последнего обновления сдвинулась иначе, чем у первого", i)
		}
	}
}

// Журнал показывает у «проект изменён» значения «было → стало» (исполнение 32% → 35%, статус: Задержка → Риск):
// в каждой записи есть изменения с обеими сторонами, а «стало» совпадает с тем, что в проекте сейчас.
func TestPlanProjectUpdatesCarryFromAndTo(t *testing.T) {
	for _, pr := range Build(runTimes[0]).Projects {
		for _, e := range pr.Events {
			if e.Action != domain.ActionProjectUpdated {
				continue
			}
			changes, ok := e.Details["changes"].([]map[string]string)
			if !ok || len(changes) == 0 {
				t.Fatalf("проект %q: у записи «изменён» нет изменений", pr.Name)
			}
			got := map[string]string{}
			for _, c := range changes {
				if c["from"] == "" || c["to"] == "" || c["from"] == c["to"] {
					t.Errorf("проект %q: изменение %+v без «было → стало»", pr.Name, c)
				}
				got[c["field"]] = c["to"]
			}
			if to := got["progress"]; to != strconv.Itoa(pr.Progress) {
				t.Errorf("проект %q: в журнале исполнение стало %q, в проекте %d", pr.Name, to, pr.Progress)
			}
			if to, has := got["status"]; has && to != pr.Status {
				t.Errorf("проект %q: в журнале статус стал %q, в проекте %q", pr.Name, to, pr.Status)
			}
		}
	}
}

// Администратор системы есть в наборе: без отдела (отдел бывает только у начальника отдела) и без поручений.
func TestPlanHasAdminWithoutBusinessData(t *testing.T) {
	var admins []UserPlan
	for _, u := range users {
		if u.Role == "admin" {
			admins = append(admins, u)
		}
	}
	if len(admins) != 1 || admins[0].Login != "admin" || admins[0].FullName != "Администратор системы" || admins[0].Dept != -1 {
		t.Fatalf("администратор в сиде: %+v", admins)
	}
	for _, o := range Build(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)).Assignments {
		for _, e := range o.Events {
			if e.Actor < ActorChief || e.Actor > ActorAssignee {
				t.Errorf("%s: событие не от начальника, помощника или исполнителя", o.Number)
			}
		}
	}
}
