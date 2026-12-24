package migrate

import (
	"testing"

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
