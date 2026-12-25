package migrate

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"taskdashboard/migrations"
)

func TestCheckSafe(t *testing.T) {
	bad := []string{
		"DROP TABLE orders;",
		"  drop table orders;",
		"TRUNCATE orders;",
		"truncate table orders;",
		"DELETE FROM orders;",
		"ALTER TABLE orders DROP COLUMN title;",
		"CREATE TABLE a (id INT);\nDROP INDEX a_idx;",
		// замена CHECK разрешена только в точном виде
		"ALTER TABLE a DROP CONSTRAINT a_check;",
		"ALTER TABLE a DROP CONSTRAINT a_check, ADD CONSTRAINT b_check CHECK (x > 0);",
		"ALTER TABLE a DROP CONSTRAINT a_key, ADD CONSTRAINT a_key UNIQUE (x);",
		"ALTER TABLE a DROP CONSTRAINT a_check, ADD CONSTRAINT a_check CHECK (x > 0), DROP COLUMN y;",
		"ALTER TABLE a DROP COLUMN a_check, ADD CONSTRAINT a_check CHECK (x > 0);",
		"ALTER TABLE a DROP CONSTRAINT a_check, ADD CONSTRAINT a_check CHECK (x > 0);\nDROP TABLE b;",
	}
	for _, s := range bad {
		if err := CheckSafe("x.sql", s); err == nil {
			t.Errorf("CheckSafe пропустил %q", s)
		}
	}
	good := []string{
		"CREATE TABLE a (id INT);",
		"ALTER TABLE a ADD COLUMN b INT;",
		"CREATE TRIGGER t BEFORE UPDATE OR DELETE ON a FOR EACH ROW EXECUTE FUNCTION f();",
		"CREATE TRIGGER t\n    BEFORE TRUNCATE ON a FOR EACH STATEMENT EXECUTE FUNCTION f();",
		"-- в комментарии можно писать про drop",
		"INSERT INTO a VALUES (1) ON CONFLICT DO NOTHING;",
		"ALTER TABLE a DROP CONSTRAINT a_check, ADD CONSTRAINT a_check CHECK (x IN (1, 2, 3));",
		"alter table a drop constraint a_check,\n  add constraint a_check check (x in (1));",
	}
	for _, s := range good {
		if err := CheckSafe("x.sql", s); err != nil {
			t.Errorf("CheckSafe отклонил %q: %v", s, err)
		}
	}
}

func TestEmbeddedMigrationsAreSafeAndOrdered(t *testing.T) {
	all, err := load(migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("нет миграций")
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].version >= all[i].version {
			t.Errorf("версии не по возрастанию: %s, %s", all[i-1].version, all[i].version)
		}
	}
}

func TestLoadOrdersAndRejectsUnsafe(t *testing.T) {
	good := fstest.MapFS{
		"0002_b.sql": {Data: []byte("CREATE TABLE b (id INT);")},
		"0001_a.sql": {Data: []byte("CREATE TABLE a (id INT);")},
		"readme.txt": {Data: []byte("не миграция")},
	}
	all, err := load(good)
	if err != nil || len(all) != 2 || all[0].version != "0001_a" || all[1].version != "0002_b" {
		t.Fatalf("load: %v, %+v", err, all)
	}
	// небезопасная миграция останавливает всё до обращения к БД: ничего не применится
	bad := fstest.MapFS{
		"0001_a.sql": {Data: []byte("CREATE TABLE a (id INT);")},
		"0002_b.sql": {Data: []byte("DROP TABLE a;")},
	}
	if _, err := load(bad); err == nil || !strings.Contains(err.Error(), "0002_b.sql") {
		t.Fatalf("load пропустил DROP или не назвал файл: %v", err)
	}
}

func TestReportMessagesAndFailure(t *testing.T) {
	var logs []string
	logf := func(f string, a ...any) { logs = append(logs, fmt.Sprintf(f, a...)) }

	if err := report(logf, func() ([]string, error) { return []string{"0001_a", "0002_b"}, nil }); err != nil ||
		!slices.Equal(logs, []string{"применена 0001_a", "применена 0002_b"}) {
		t.Fatalf("применены: %v %v", err, logs)
	}
	logs = nil
	if err := report(logf, func() ([]string, error) { return nil, nil }); err != nil || !slices.Equal(logs, []string{"миграции актуальны"}) {
		t.Fatalf("актуальны: %v %v", err, logs)
	}
	// упала вторая: первая записана в лог, ошибка называет миграцию, «актуальны» не пишется
	logs = nil
	boom := errors.New("миграция 0002_b: syntax error")
	err := report(logf, func() ([]string, error) { return []string{"0001_a"}, boom })
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "0002_b") ||
		!slices.Equal(logs, []string{"применена 0001_a"}) {
		t.Fatalf("сбой: %v %v", err, logs)
	}
}
