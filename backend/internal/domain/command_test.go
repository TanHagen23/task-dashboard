package domain

import (
	"slices"
	"testing"
)

func TestRoleMay(t *testing.T) {
	want := map[Command][]Role{
		CommandCreate:   {RoleAssistant},
		CommandAccept:   {RoleExecutor},
		CommandProgress: {RoleExecutor},
		CommandSubmit:   {RoleExecutor},
		CommandApprove:  {RoleChief},
		CommandReturn:   {RoleChief},
		CommandPostpone: {RoleAssistant},
	}
	for c, roles := range want {
		for _, r := range []Role{RoleChief, RoleAssistant, RoleExecutor} {
			if got := RoleMay(c, r); got != slices.Contains(roles, r) {
				t.Errorf("RoleMay(%s, %s) = %v", c, r, got)
			}
		}
	}
	if RoleMay("unknown", RoleChief) || RoleMay(CommandApprove, "") {
		t.Error("неизвестная команда или роль должны быть запрещены")
	}
}

func TestStatusAllows(t *testing.T) {
	type row struct {
		c       Command
		allowed []Status
	}
	rows := []row{
		{CommandAccept, []Status{StatusNew}},
		{CommandProgress, []Status{StatusInProgress}},
		{CommandSubmit, []Status{StatusNew, StatusInProgress}},
		{CommandApprove, []Status{StatusInReview}},
		{CommandReturn, []Status{StatusInReview}},
		{CommandPostpone, []Status{StatusNew, StatusInProgress, StatusInReview}},
	}
	for _, r := range rows {
		for _, s := range []Status{StatusNew, StatusInProgress, StatusInReview, StatusDone} {
			if got := StatusAllows(r.c, s); got != slices.Contains(r.allowed, s) {
				t.Errorf("StatusAllows(%s, %s) = %v", r.c, s, got)
			}
		}
	}
}

func TestNextStatus(t *testing.T) {
	want := map[Command]Status{
		CommandAccept: StatusInProgress, CommandSubmit: StatusInReview,
		CommandApprove: StatusDone, CommandReturn: StatusInProgress,
	}
	for c, s := range want {
		if got, ok := NextStatus(c); !ok || got != s {
			t.Errorf("NextStatus(%s) = %s, %v", c, got, ok)
		}
		// каждая смена статуса должна быть разрешённым переходом из статуса, где команда доступна
		for _, from := range []Status{StatusNew, StatusInProgress, StatusInReview, StatusDone} {
			if StatusAllows(c, from) && !CanTransition(from, s) {
				t.Errorf("%s: из %s в %s перехода нет", c, from, s)
			}
		}
	}
	for _, c := range []Command{CommandProgress, CommandPostpone, CommandCreate} {
		if _, ok := NextStatus(c); ok {
			t.Errorf("%s не меняет статус", c)
		}
	}
}

func TestAvailable(t *testing.T) {
	cases := []struct {
		name     string
		role     Role
		assignee bool
		status   Status
		want     []Command
	}{
		{"исполнитель, новое", RoleExecutor, true, StatusNew, []Command{CommandAccept, CommandSubmit}},
		{"исполнитель, в работе", RoleExecutor, true, StatusInProgress, []Command{CommandProgress, CommandSubmit}},
		{"исполнитель, на проверке", RoleExecutor, true, StatusInReview, []Command{}},
		{"исполнитель, исполнено", RoleExecutor, true, StatusDone, []Command{}},
		{"чужое поручение", RoleExecutor, false, StatusNew, []Command{}},
		{"начальник, на проверке", RoleChief, false, StatusInReview, []Command{CommandApprove, CommandReturn}},
		{"начальник, в работе", RoleChief, false, StatusInProgress, []Command{}},
		{"помощник, в работе", RoleAssistant, false, StatusInProgress, []Command{CommandPostpone}},
		{"помощник, исполнено", RoleAssistant, false, StatusDone, []Command{}},
	}
	for _, c := range cases {
		got := Available(c.role, c.assignee, c.status)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, ожидалось %v", c.name, got, c.want)
		}
	}
}

func TestValidProgress(t *testing.T) {
	for p, want := range map[int]bool{-1: false, 0: true, 50: true, 99: true, 100: false} {
		if got := ValidProgress(p); got != want {
			t.Errorf("ValidProgress(%d) = %v", p, got)
		}
	}
}
