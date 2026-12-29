// Проверка словарей интерфейса: node --experimental-strip-types --no-warnings scripts/check-i18n.mjs
// (то же делает `npm run check:i18n`). Ничего не пишет, только читает frontend/src/i18n/*.ts и docs/tj-review.md.
//
// Что проверяет сверх tsc (tsc следит за составом ключей, тип Dict берётся из ru.ts):
//   1. те же ключи в ru и tj (на случай, если tsc не запускали);
//   2. в каждом тексте те же подстановки {имя}: потерянная подстановка даёт «пустое» место в фразе;
//   3. таджикский текст не совпадает с русским (непереведённая строка), кроме явного списка;
//   4. в таджикском нет букв ы, щ, ь: их в таджикском алфавите нет, значит, в текст попал русский;
//   5. ключи, перечисленные в docs/tj-review.md, существуют в словаре.
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { flatten, loadDicts } from "./lib/i18n.mjs";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const { ru, tj } = await loadDicts();

// Строки, которые одинаковы в обоих языках сознательно: названия языков, год, единицы, шаблоны без слов
// и заимствованные слова, одинаково пишущиеся по-русски и по-таджикски (логин, статус, файл, журнал, администратор).
const SAME_ON_PURPOSE = new Set([
  "lang.ru", "lang.tj", "lang.ruShort", "lang.tjShort", "footer.copyright", "units.kb", "units.mb", "units.bytes",
  "rowAction.label", "project.event.change", "users.event.change",
  "auth.login", "users.login", "nav.journal", "role.admin", "users.roleName.admin",
  "assignment.status", "list.statusFilter", "project.status", "project.statusFilter", "users.status",
  "journal.file", "detail.file",
]);

const a = flatten(ru);
const b = flatten(tj);
const problems = [];
const placeholders = (s) => [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(",");

for (const key of a.keys()) if (!b.has(key)) problems.push(`нет в tj.ts: ${key}`);
for (const key of b.keys()) if (!a.has(key)) problems.push(`лишний ключ в tj.ts: ${key}`);

for (const [key, ruText] of a) {
  const tjText = b.get(key);
  if (tjText === undefined) continue;
  if (placeholders(ruText) !== placeholders(tjText)) {
    problems.push(`подстановки не совпадают: ${key}: ru {${placeholders(ruText)}} / tj {${placeholders(tjText)}}`);
  }
  if (tjText === ruText && !SAME_ON_PURPOSE.has(key)) problems.push(`не переведено (текст как в ru.ts): ${key}`);
  if (tjText.trim() === "") problems.push(`пустой текст: ${key}`);
  if (/[ыщьЫЩЬ]/.test(tjText) && !SAME_ON_PURPOSE.has(key)) problems.push(`русская буква (ы, щ, ь) в таджикском тексте: ${key}: ${tjText}`);
}

// docs/tj-review.md: ключи в первом столбце таблицы, в обратных кавычках
try {
  const doc = readFileSync(join(root, "docs", "tj-review.md"), "utf8");
  const keys = [...doc.matchAll(/^\|\s*`([A-Za-z0-9_.]+)`\s*\|/gm)].map((m) => m[1]);
  for (const key of keys) if (!b.has(key)) problems.push(`docs/tj-review.md: такого ключа нет в словаре: ${key}`);
  console.log(`docs/tj-review.md: ключей на проверку — ${keys.length}`);
} catch {
  problems.push("нет файла docs/tj-review.md");
}

console.log(`ключей: ru ${a.size}, tj ${b.size}`);
if (problems.length) {
  console.error(`\nПроблем: ${problems.length}\n- ` + problems.join("\n- "));
  process.exit(1);
}
console.log("словари согласованы");
