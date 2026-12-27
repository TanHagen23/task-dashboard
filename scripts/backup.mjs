// Резервная копия данных приложения через pg_dump. Только чтение: базу не меняет.
//   npm run backup
// Результат в backups/ (папка в .gitignore): td-<база>-<схема>-<дата>.sql и, если есть файлы-доказательства,
// рядом папка с их копией. Что копируется — схема из DATABASE_URL (search_path) или public.
// Для согласованной копии остановите сервер: база и папка с файлами копируются не одновременно, и запись,
// сделанная между ними, может остаться в дампе без файла. Неудавшаяся копия переименовывается в *.incomplete.
import { cpSync, existsSync, mkdirSync, readdirSync, renameSync, statSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { isAbsolute, join } from "node:path";
import { BACKEND, ROOT, parseDatabaseUrl, pgEnv, settings } from "./lib/env.mjs";
import { findPg } from "./lib/pgbin.mjs";

const IDENT = /^[a-z_][a-z0-9_]*$/;

function stamp(d = new Date()) {
  const p = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}${p(d.getSeconds())}`;
}

/** Оборванную копию не оставляем под обычным именем: restore её не примет, и по ошибке она не пригодится. Ничего не удаляется. */
function markIncomplete(file, reason) {
  let note = "";
  if (existsSync(file)) {
    try {
      renameSync(file, `${file}.incomplete`);
      note = ` Файл переименован в ${file}.incomplete, не используйте его.`;
    } catch (err) {
      note = ` Не удалось переименовать ${file} (${err.message}): не используйте его.`;
    }
  }
  return new Error(`${reason}.${note}`);
}

function main() {
  const env = settings();
  const db = parseDatabaseUrl(env.DATABASE_URL);
  if (!IDENT.test(db.schema)) throw new Error(`схема «${db.schema}» в DATABASE_URL: ожидаются строчные латинские буквы, цифры и _`);

  const dir = join(ROOT, "backups");
  mkdirSync(dir, { recursive: true });
  const base = `td-${db.database}-${db.schema}-${stamp()}`;
  const file = join(dir, `${base}.sql`);
  if (existsSync(file)) throw new Error(`файл уже есть: ${file}`);

  // --no-owner/--no-privileges: копия восстанавливается любой ролью; --schema: только данные приложения
  const args = [
    "--format=plain",
    "--schema=" + db.schema,
    "--no-owner",
    "--no-privileges",
    "--no-comments",
    "--no-password",
    "--file=" + file,
  ];
  console.log(`pg_dump: база ${db.database}, схема ${db.schema} → ${file}`);
  console.log("Для согласованной копии остановите сервер: файлы и база копируются не одновременно.");
  const run = spawnSync(findPg("pg_dump"), args, { env: pgEnv(db), stdio: ["ignore", "inherit", "inherit"] });
  if (run.error) throw markIncomplete(file, run.error.message);
  if (run.status !== 0) throw markIncomplete(file, `pg_dump завершился с кодом ${run.status}`);

  const size = statSync(file).size;
  if (size < 1000) throw markIncomplete(file, `копия подозрительно мала (${size} байт)`);
  console.log(`готово: ${(size / 1024).toFixed(0)} КБ`);

  // файлы-доказательства лежат вне базы (UPLOAD_DIR), копируем рядом
  const upload = env.UPLOAD_DIR || "uploads";
  const src = isAbsolute(upload) ? upload : join(BACKEND, upload);
  if (existsSync(src) && readdirSync(src).length > 0) {
    cpSync(src, join(dir, `${base}-uploads`), { recursive: true, errorOnExist: true });
    console.log(`файлы-доказательства: ${src} → backups/${base}-uploads`);
  } else {
    console.log("файлов-доказательств нет: копировать нечего");
  }
}

try {
  main();
} catch (err) {
  console.error("Ошибка:", err.message);
  process.exit(1);
}
