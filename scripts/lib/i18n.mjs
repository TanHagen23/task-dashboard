// Словари интерфейса для скриптов: читает frontend/src/i18n/ru.ts и tj.ts как есть.
// Нужен Node 22.6+ с флагом --experimental-strip-types (в npm-скриптах он уже указан; с Node 23.6 флаг не нужен).
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const dir = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "frontend", "src", "i18n");

/** { ru, tj } — вложенные объекты словарей. */
export async function loadDicts() {
  const { ru } = await import(pathToFileURL(join(dir, "ru.ts")).href);
  const { tj } = await import(pathToFileURL(join(dir, "tj.ts")).href);
  return { ru, tj };
}

/** Плоская карта «ключ → текст»: auth.title → "Вход". */
export function flatten(obj, prefix = "", out = new Map()) {
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix + k;
    if (typeof v === "string") out.set(key, v);
    else flatten(v, key + ".", out);
  }
  return out;
}
