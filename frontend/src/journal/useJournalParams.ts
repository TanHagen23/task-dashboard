import { useEffect, useState } from "react";
import { putParam, useQueryParams } from "../shared/router/useQueryParams";

const SEARCH_DELAY_MS = 300;

/**
 * Фильтры журнала живут в адресе (?action=&executor=&from=&to=&q=&page=): после карточки поручения
 * «назад» возвращает к тому же виду. Смена любого фильтра возвращает на первую страницу.
 * Поиск обновляет адрес с задержкой, пока человек печатает, запросы на сервер не уходят.
 */
export function useJournalParams() {
  const { params, update } = useQueryParams();
  const urlQuery = params.get("q") ?? "";
  const [typed, setTyped] = useState(urlQuery);

  const set = (changes: Record<string, string>, replace = false) =>
    update((next) => {
      for (const [key, value] of Object.entries(changes)) putParam(next, key, value);
      if (!("page" in changes)) next.delete("page");
    }, replace);

  // адрес изменили снаружи («Сбросить», кнопка «назад»): поле поиска показывает то же
  useEffect(() => setTyped(urlQuery), [urlQuery]);

  useEffect(() => {
    if (typed.trim() === urlQuery) return;
    const timer = window.setTimeout(() => set({ q: typed.trim() }, true), SEARCH_DELAY_MS);
    return () => window.clearTimeout(timer);
    // set собирается заново на каждый рендер, а нужен только текст поиска
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [typed, urlQuery]);

  const page = Math.max(1, Number(params.get("page")) || 1);
  const filters = {
    action: params.get("action") ?? "",
    executor: params.get("executor") ?? "",
    from: params.get("from") ?? "",
    to: params.get("to") ?? "",
  };
  // то, что уходит на сервер: порядок ключей постоянный, чтобы одинаковый вид давал одинаковый запрос
  const query = new URLSearchParams(
    Object.entries({ ...filters, q: urlQuery, page: page > 1 ? String(page) : "" }).filter(([, v]) => v),
  ).toString();

  return {
    ...filters,
    typed,
    page,
    query,
    filtered: Boolean(filters.action || filters.executor || filters.from || filters.to || urlQuery),
    setTyped,
    setAction: (v: string) => set({ action: v }),
    setExecutor: (v: string) => set({ executor: v }),
    setFrom: (v: string) => set({ from: v }),
    setTo: (v: string) => set({ to: v }),
    setPage: (n: number) => set({ page: n > 1 ? String(n) : "" }),
    // сервер сжал страницу за последней до последней: адрес приводим к ней, не добавляя запись в историю
    syncPage: (n: number) => set({ page: n > 1 ? String(n) : "" }, true),
    reset: () => {
      setTyped("");
      update((next) => {
        for (const k of [...next.keys()]) next.delete(k);
      }, true);
    },
  };
}
