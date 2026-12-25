// Package migrate применяет SQL-миграции только вперёд.
// Откатов нет, а разрушающие команды в миграциях запрещены (см. CheckSafe).
package migrate

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const lockKey = 7_301_226 // pg_advisory_xact_lock, чтобы два процесса не мигрировали одновременно

// Эвристика по началу строки: DROP, TRUNCATE, DELETE FROM и ALTER TABLE … DROP.
// Это страховка от ошибки, а не парсер SQL.
var destructive = regexp.MustCompile(`(?im)^\s*(drop\s|truncate\s|delete\s+from\s|alter\s+table\s+\S+\s+drop\s)`)

// Единственное исключение — замена CHECK на CHECK с тем же именем в одной команде:
// «ALTER TABLE t DROP CONSTRAINT c, ADD CONSTRAINT c CHECK (…)». Так в PostgreSQL расширяют
// список допустимых значений (например, действий журнала); строки таблицы не меняются.
var replaceCheck = regexp.MustCompile(`(?is)^\s*alter\s+table\s+(\S+)\s+drop\s+constraint\s+(\S+)\s*,\s*add\s+constraint\s+(\S+)\s+check\s*\(`)
var dropWord = regexp.MustCompile(`(?i)\bdrop\b`)

// CheckSafe возвращает ошибку, если миграция содержит разрушающую команду.
func CheckSafe(name, sql string) error {
	for _, loc := range destructive.FindAllStringIndex(sql, -1) {
		if replacesCheck(sql[loc[0]:]) {
			continue
		}
		m := sql[loc[0]:loc[1]]
		return fmt.Errorf("миграция %s содержит разрушающую команду %q: миграции только добавляют", name, strings.TrimSpace(m))
	}
	return nil
}

// replacesCheck: команда (до «;») — замена CHECK тем же именем, и больше в ней ничего не удаляется.
func replacesCheck(rest string) bool {
	stmt, _, _ := strings.Cut(rest, ";")
	m := replaceCheck.FindStringSubmatchIndex(stmt)
	if m == nil {
		return false
	}
	if !strings.EqualFold(stmt[m[4]:m[5]], stmt[m[6]:m[7]]) {
		return false
	}
	return !dropWord.MatchString(stmt[m[1]:])
}

type migration struct{ version, sql string }

func load(fsys fs.FS) ([]migration, error) {
	names, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	out := make([]migration, 0, len(names))
	for _, n := range names {
		b, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		if err := CheckSafe(n, string(b)); err != nil {
			return nil, err
		}
		out = append(out, migration{version: strings.TrimSuffix(n, ".sql"), sql: string(b)})
	}
	return out, nil
}

// Up применяет ещё не применённые миграции, каждую в своей транзакции. Возвращает их версии.
func Up(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) ([]string, error) {
	all, err := load(fsys)
	if err != nil {
		return nil, err
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return nil, fmt.Errorf("schema_migrations: %w", err)
	}
	var applied []string
	for _, m := range all {
		done, err := apply(ctx, pool, m)
		if err != nil {
			return applied, fmt.Errorf("миграция %s: %w", m.version, err)
		}
		if done {
			applied = append(applied, m.version)
		}
	}
	return applied, nil
}

func apply(ctx context.Context, pool *pgxpool.Pool, m migration) (bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // после Commit возвращает ErrTxClosed

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, lockKey); err != nil {
		return false, err
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, m.version).Scan(&exists); err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}
	// без аргументов pgx использует простой протокол, поэтому в файле может быть много команд
	if _, err := tx.Exec(ctx, m.sql); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, m.version); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// Auto применяет недостающие миграции и пишет в лог, что сделано: так делают и команда migrate,
// и запуск serve перед стартом сервера (те же проверки CheckSafe, только добавление, применённые не повторяются).
// Если миграция упала, возвращается ошибка с её именем: serve в этом случае не стартует.
func Auto(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS, logf func(format string, args ...any)) error {
	return report(logf, func() ([]string, error) { return Up(ctx, pool, fsys) })
}

func report(logf func(string, ...any), up func() ([]string, error)) error {
	applied, err := up()
	for _, v := range applied {
		logf("применена %s", v)
	}
	if err != nil {
		return fmt.Errorf("миграции не применены, база осталась как была до неудачной миграции: %w", err)
	}
	if len(applied) == 0 {
		logf("миграции актуальны")
	}
	return nil
}

// Current возвращает последнюю применённую версию («» — ничего не применено).
func Current(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	var v *string
	err := pool.QueryRow(ctx, `SELECT max(version) FROM schema_migrations`).Scan(&v)
	if err != nil {
		if isMissingTable(err) {
			return "", nil
		}
		return "", err
	}
	if v == nil {
		return "", nil
	}
	return *v, nil
}

func isMissingTable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42P01" // undefined_table
}
