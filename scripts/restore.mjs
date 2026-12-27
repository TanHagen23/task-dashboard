// Восстановление копии из backups/ в НОВУЮ схему той же базы. Поверх существующего не пишет никогда.
//   npm run restore -- backups/td-….sql td_restore
// Схема с таким именем уже есть — отказ до всякой записи. Всё выполняется одной транзакцией:
// при любой ошибке не остаётся ничего. Данные других схем (в том числе рабочей) не затрагиваются.
// Копия должна быть дописана до конца (последняя строка pg_dump), оборванную (*.incomplete) не принимаем.
import { readFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { resolve } from "node:path";
import { parseDatabaseUrl, pgEnv, settings } from "./lib/env.mjs";
import { findPg } from "./lib/pgbin.mjs";

const IDENT = /^[a-z][a-z0-9_]{0,40}$/;
const RESERVED = /^(public|information_schema|pg_.*)$/;
const DUMP_END = "PostgreSQL database dump complete"; // pg_dump пишет её последней, когда дамп записан целиком

/** Подставляет имя новой схемы вместо исходной в SQL, не трогая строки данных между COPY … FROM stdin и «\.». */
function retarget(dump, from, to) {
  const re = new RegExp(`\\b${from}\\.`, "g");
  let inCopy = false;
  return dump
    .split("\n")
    .map((line) => {
      if (inCopy) {
        if (line === "\\." || line === "\\.\r") inCopy = false;
        return line;
      }
      if (/^COPY .* FROM stdin;\r?$/.test(line)) inCopy = true;
      // схему создаём сами выше; свою строку CREATE SCHEMA из копии (её нет только у public) убираем
      if (line.startsWith(`CREATE SCHEMA ${from};`)) return `-- ${line}`;
      return line.replace(re, `${to}.`);
    })
    .join("\n");
}

function psql(db, args, input) {
  return spawnSync(findPg("psql"), ["--no-psqlrc", "--no-password", ...args], {
    env: pgEnv(db),
    input,
    encoding: "utf8",
    maxBuffer: 256 * 1024 * 1024,
  });
}

function main() {
  const [fileArg, target] = process.argv.slice(2);
  if (!fileArg || !target) {
    throw new Error("использование: npm run restore -- <файл копии из backups/> <имя НОВОЙ схемы, например td_restore>");
  }
  if (!IDENT.test(target) || RESERVED.test(target)) {
    throw new Error(`имя схемы «${target}» не подходит: строчные латинские буквы, цифры и _, не public и не служебное`);
  }
  if (/\.incomplete$/i.test(fileArg)) throw new Error("это оборванная копия (*.incomplete): сделайте новую командой npm run backup");
  const dump = readFileSync(resolve(fileArg), "utf8");
  if (!dump.includes(DUMP_END)) {
    throw new Error(`в конце файла нет строки «${DUMP_END}»: копия оборвана, восстанавливать её нельзя. Сделайте новую командой npm run backup`);
  }
  const source = /^CREATE TABLE (\w+)\./m.exec(dump)?.[1];
  if (!source) throw new Error("в файле нет CREATE TABLE: это не копия, сделанная npm run backup");
  if (source === target) throw new Error("новая схема должна называться иначе, чем в копии");

  const db = parseDatabaseUrl(settings().DATABASE_URL);

  // 1. Цель должна быть свободна: проверяем до записи, и CREATE SCHEMA ниже без IF NOT EXISTS подстрахует.
  const probe = psql(db, ["-tA", "-c", `SELECT 1 FROM pg_namespace WHERE nspname = '${target}'`]);
  if (probe.status !== 0) throw new Error(`не удалось проверить базу: ${probe.stderr.trim()}`);
  if (probe.stdout.trim() !== "") {
    throw new Error(`схема «${target}» уже существует. Поверх существующей не восстанавливаем: выберите другое имя`);
  }

  // 2. Одна транзакция: создать схему и залить копию с переименованной схемой.
  const sql = `CREATE SCHEMA ${target};\n${retarget(dump, source, target)}`;
  console.log(`восстановление: схема «${source}» из копии → новая схема «${target}» в базе ${db.database}`);
  const run = psql(db, ["--single-transaction", "-v", "ON_ERROR_STOP=1", "-q", "-f", "-"], sql);
  if (run.error) throw new Error(`не удалось запустить psql: ${run.error.message}. Ничего не создано`);
  if (run.status !== 0) {
    throw new Error(`psql завершился с кодом ${run.status}, ничего не создано (транзакция откатена):\n${(run.stderr ?? "").trim()}`);
  }

  // итоговая проверка: схема действительно создана и в ней читаются поручения
  const count = psql(db, ["-tA", "-c", `SELECT count(*) FROM ${target}.orders`]);
  if (count.error || count.status !== 0 || !/^\d+$/.test(count.stdout.trim())) {
    const why = count.error ? count.error.message : `код ${count.status}: ${(count.stderr ?? "").trim()}`;
    throw new Error(`копия залита, но проверка не прошла (${why}). Проверьте схему «${target}» вручную, не используйте её до проверки`);
  }
  console.log(`готово. Поручений в «${target}»: ${count.stdout.trim()}`);
  console.log(`Чтобы открыть приложение на этих данных, добавьте в конец DATABASE_URL (backend/.env): ?search_path=${target}`);
  console.log("Файлы-доказательства из папки *-uploads рядом с копией положите в UPLOAD_DIR.");
}

try {
  main();
} catch (err) {
  console.error("Ошибка:", err.message);
  process.exit(1);
}
