// Поиск pg_dump и psql: PG_BIN (папка bin), затем PATH, затем стандартная установка PostgreSQL.
import { existsSync, readdirSync } from "node:fs";
import { delimiter, join } from "node:path";

const EXE = process.platform === "win32" ? ".exe" : "";

function candidates() {
  const dirs = [];
  if (process.env.PG_BIN) dirs.push(process.env.PG_BIN);
  dirs.push(...(process.env.PATH ?? "").split(delimiter).filter(Boolean));
  const roots =
    process.platform === "win32"
      ? ["C:\\Program Files\\PostgreSQL"]
      : ["/usr/lib/postgresql", "/opt/homebrew/opt", "/Library/PostgreSQL"];
  for (const root of roots) {
    if (!existsSync(root)) continue;
    // свежие версии первыми: 18, 17, …
    const versions = readdirSync(root).sort((a, b) => parseInt(b.replace(/\D/g, ""), 10) - parseInt(a.replace(/\D/g, ""), 10));
    for (const v of versions) dirs.push(join(root, v, "bin"));
  }
  return dirs;
}

/** Полный путь к программе PostgreSQL (pg_dump, psql). */
export function findPg(name) {
  for (const dir of candidates()) {
    const full = join(dir, name + EXE);
    if (existsSync(full)) return full;
  }
  throw new Error(`не найден ${name}: поставьте клиент PostgreSQL или задайте PG_BIN (папка bin, например C:\\Program Files\\PostgreSQL\\18\\bin)`);
}
