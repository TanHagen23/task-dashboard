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

export function t(key: MessageKey): string {
  let cur: unknown = dictionaries[locale];
  for (const part of key.split(".")) {
    cur = (cur as Record<string, unknown>)[part];
  }
  return cur as string;
}
