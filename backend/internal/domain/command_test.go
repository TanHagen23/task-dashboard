package domain

import (
	"slices"
	"strings"
	"testing"
)

func TestRoleMay(t *testing.T) {
	want := map[Command][]Role{
		CommandCreate:    {RoleAssistant},
		CommandAccept:    {RoleExecutor},
		CommandProgress:  {RoleExecutor},
		CommandSubmit:    {RoleExecutor},
		CommandApprove:   {RoleChief},
		CommandReturn:    {RoleChief},
		CommandPostpone:  {RoleAssistant},
		CommandArchive:   {RoleAssistant},
		CommandUnarchive: {RoleAssistant},
		// пользователей ведёт только администратор, а ему не достаётся ни одно действие над поручениями
		CommandUserCreate: {RoleAdmin}, CommandUserEdit: {RoleAdmin}, CommandUserResetPassword: {RoleAdmin},
		CommandUserDisable: {RoleAdmin}, CommandUserEnable: {RoleAdmin},
		CommandProjectCreate: {RoleAssistant}, CommandProjectEdit: {RoleAssistant},
	}
	for c, roles := range want {
		for _, r := range Roles {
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
		{CommandArchive, []Status{StatusDone}},
		{CommandUnarchive, []Status{StatusDone}},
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
	for _, c := range []Command{CommandProgress, CommandPostpone, CommandCreate, CommandArchive, CommandUnarchive, CommandProject, CommandProjectCreate, CommandProjectEdit} {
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
		archived bool
		want     []Command
	}{
		{"исполнитель, новое", RoleExecutor, true, StatusNew, false, []Command{CommandAccept, CommandSubmit}},
		{"исполнитель, в работе", RoleExecutor, true, StatusInProgress, false, []Command{CommandProgress, CommandSubmit}},
		{"исполнитель, на проверке", RoleExecutor, true, StatusInReview, false, []Command{}},
		{"исполнитель, исполнено", RoleExecutor, true, StatusDone, false, []Command{}},
		{"исполнитель, в архиве", RoleExecutor, true, StatusDone, true, []Command{}},
		{"чужое поручение", RoleExecutor, false, StatusNew, false, []Command{}},
		{"начальник, на проверке", RoleChief, false, StatusInReview, false, []Command{CommandApprove, CommandReturn}},
		{"начальник, в работе", RoleChief, false, StatusInProgress, false, []Command{}},
		{"начальник, в архиве", RoleChief, false, StatusDone, true, []Command{}},
		{"помощник, в работе", RoleAssistant, false, StatusInProgress, false, []Command{CommandPostpone, CommandProject}},
		{"помощник, исполнено", RoleAssistant, false, StatusDone, false, []Command{CommandArchive, CommandProject}},
		{"помощник, в архиве", RoleAssistant, false, StatusDone, true, []Command{CommandUnarchive}},
	}
	for _, c := range cases {
		got := Available(c.role, c.assignee, c.status, c.archived)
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

func TestArchiveAllows(t *testing.T) {
	for _, c := range allCommands {
		if ArchiveAllows(c, true) != (c == CommandUnarchive) {
			t.Errorf("%s в архиве: %v", c, ArchiveAllows(c, true))
		}
		if ArchiveAllows(c, false) == (c == CommandUnarchive) {
			t.Errorf("%s вне архива: %v", c, ArchiveAllows(c, false))
		}
	}
}

func TestAdminHasNoAssignmentCommands(t *testing.T) {
	for _, s := range []Status{StatusNew, StatusInProgress, StatusInReview, StatusDone} {
		for _, archived := range []bool{false, true} {
			if got := Available(RoleAdmin, false, s, archived); len(got) != 0 {
				t.Errorf("администратору доступно над поручением (%s, архив %v): %v", s, archived, got)
			}
		}
	}
	if !RoleAdmin.Valid() || Role("boss").Valid() {
		t.Error("Role.Valid: admin допустим, boss нет")
	}
}

func TestValidLogin(t *testing.T) {
	for login, want := range map[string]bool{
		"admin": true, "Head_Network": true, "a_1": true, "abc": true, strings.Repeat("a", 32): true,
		"ab": false, "": false, strings.Repeat("a", 33): false, "иван": false, "a b": false, "a-b": false, "a.b": false, "a@b": false, "a\nb": false,
	} {
		if got := ValidLogin(login); got != want {
			t.Errorf("ValidLogin(%q) = %v, ожидалось %v", login, got, want)
		}
	}
}
