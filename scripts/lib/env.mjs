// Общие помощники скриптов: чтение backend/.env и разбор DATABASE_URL.
// Значения секретов никуда не печатаются: ни сам пароль, ни строка подключения целиком.
import { existsSync, readFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

export const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
export const BACKEND = join(ROOT, "backend");

/** Читает KEY=VALUE из файла так же, как backend/internal/config: без перекрытия уже заданных переменных. */
export function loadDotEnv(path = join(BACKEND, ".env")) {
  const out = {};
  if (!existsSync(path)) return out;
  for (const raw of readFileSync(path, "utf8").split(/\r?\n/)) {
    const line = raw.trim();
    if (!line || line.startsWith("#")) continue;
    const eq = line.indexOf("=");
    if (eq < 0) continue;
    out[line.slice(0, eq).trim()] = line.slice(eq + 1).trim().replace(/^["']|["']$/g, "");
  }
  return out;
}

/** Окружение процесса важнее файла (как в Go-части). */
export function settings(path) {
  const fromFile = loadDotEnv(path);
  return new Proxy(fromFile, { get: (t, k) => process.env[k] ?? t[k] });
}

/** Разбор postgres://user:pass@host:port/db?search_path=x в части для переменных PG*. */
export function parseDatabaseUrl(url) {
  if (!url) throw new Error("не задан DATABASE_URL (см. backend/.env.example)");
  let u;
  try {
    u = new URL(url);
  } catch {
    throw new Error("DATABASE_URL не разобрать: ожидается postgres://пользователь:пароль@хост:порт/база");
  }
  if (u.protocol !== "postgres:" && u.protocol !== "postgresql:") throw new Error("DATABASE_URL должен начинаться с postgres://");
  return {
    host: u.hostname || "127.0.0.1",
    port: u.port || "5432",
    user: decodeURIComponent(u.username),
    password: decodeURIComponent(u.password),
    database: decodeURIComponent(u.pathname.replace(/^\//, "")),
    schema: u.searchParams.get("search_path") || "public",
  };
}

/** Окружение для psql/pg_dump: пароль только в переменной процесса, не в аргументах (их видно в списке процессов). */
export function pgEnv(db) {
  return {
    ...process.env,
    PGHOST: db.host,
    PGPORT: db.port,
    PGUSER: db.user,
    PGPASSWORD: db.password,
    PGDATABASE: db.database,
    PGCLIENTENCODING: "UTF8",
  };
}
