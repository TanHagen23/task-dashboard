import { ru, type Dict } from "./ru";

export type Locale = "ru";

const dictionaries: Record<Locale, Dict> = { ru };

// Пока язык один. При добавлении таджикского: расширить Locale, добавить словарь выше
// и выбирать язык здесь (настройка пользователя или переключатель).
const locale: Locale = "ru";

type Leaves<T, P extends string = ""> = {
  [K in keyof T & string]: T[K] extends string ? `${P}${K}` : Leaves<T[K], `${P}${K}.`>;
}[keyof T & string];

export type MessageKey = Leaves<Dict>;

/** Текст по ключу. В тексте {имя} заменяется значением из vars. */
export function t(key: MessageKey, vars?: Record<string, string | number>): string {
  const text = tryT(key) ?? key;
  return vars ? text.replace(/\{(\w+)\}/g, (_, name: string) => String(vars[name] ?? "")) : text;
}

/** Для ключей, собранных из данных (например код ошибки сервера): неизвестный ключ даёт undefined. */
export function tryT(key: string): string | undefined {
  let cur: unknown = dictionaries[locale];
  for (const part of key.split(".")) {
    if (typeof cur !== "object" || cur === null) return undefined;
    cur = (cur as Record<string, unknown>)[part];
  }
  return typeof cur === "string" ? cur : undefined;
}
