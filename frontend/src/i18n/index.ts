import { useSyncExternalStore } from "react";
import { ru, type Dict } from "./ru";
import { tj } from "./tj";

export type Locale = "ru" | "tj";

export const LOCALES: readonly Locale[] = ["ru", "tj"];

const dictionaries: Record<Locale, Dict> = { ru, tj };

// Значение атрибута lang у html: у таджикского код BCP 47 — tg.
const HTML_LANG: Record<Locale, string> = { ru: "ru", tj: "tg" };

const STORAGE_KEY = "td.locale";
const DEFAULT_LOCALE: Locale = "ru";

const isLocale = (v: unknown): v is Locale => v === "ru" || v === "tj";

// Хранилище может быть недоступно (режим приватности, запрет cookies): тогда язык живёт до перезагрузки.
function readStored(): Locale {
  try {
    const v = localStorage.getItem(STORAGE_KEY);
    if (isLocale(v)) return v;
  } catch {
    /* нет доступа к localStorage */
  }
  return DEFAULT_LOCALE;
}

let locale: Locale = readStored();
const listeners = new Set<() => void>();

function applyHtmlLang() {
  if (typeof document !== "undefined") document.documentElement.lang = HTML_LANG[locale];
}
applyHtmlLang();

export const getLocale = (): Locale => locale;

/** Переключает язык сразу: подписчики (useLocale) перерисовываются, выбор запоминается. */
export function setLocale(next: Locale) {
  if (next === locale) return;
  locale = next;
  try {
    localStorage.setItem(STORAGE_KEY, next);
  } catch {
    /* не запомнили: язык сменится только до перезагрузки */
  }
  applyHtmlLang();
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** Текущий язык для компонентов: смена языка перерисовывает подписавшихся. */
export function useLocale(): Locale {
  return useSyncExternalStore(subscribe, getLocale, () => DEFAULT_LOCALE);
}

type Leaves<T, P extends string = ""> = {
  [K in keyof T & string]: T[K] extends string ? `${P}${K}` : Leaves<T[K], `${P}${K}.`>;
}[keyof T & string];

export type MessageKey = Leaves<Dict>;

/** Текст по ключу. В тексте {имя} заменяется значением из vars. */
export function t(key: MessageKey, vars?: Record<string, string | number>): string {
  const text = tryT(key) ?? key;
  return vars ? text.replace(/\{(\w+)\}/g, (_, name: string) => String(vars[name] ?? "")) : text;
}

function lookup(dict: Dict, key: string): string | undefined {
  let cur: unknown = dict;
  for (const part of key.split(".")) {
    if (typeof cur !== "object" || cur === null) return undefined;
    cur = (cur as Record<string, unknown>)[part];
  }
  return typeof cur === "string" ? cur : undefined;
}

/**
 * Для ключей, собранных из данных (например код ошибки сервера): неизвестный ключ даёт undefined.
 * Нет ключа в словаре выбранного языка — берётся русский.
 */
export function tryT(key: string): string | undefined {
  return lookup(dictionaries[locale], key) ?? (locale === "ru" ? undefined : lookup(dictionaries.ru, key));
}
