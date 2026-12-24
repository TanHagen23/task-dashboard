import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../shared/api/http";
import type { JournalPage } from "./types";

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; data: JournalPage; updating: boolean };

/**
 * Страница журнала по строке запроса («action=…&page=2»). При смене фильтра или страницы прежняя таблица
 * остаётся на экране, пока грузится новая: панель с полем поиска не пропадает, ввод не теряет фокус.
 */
export function useJournal(query: string) {
  const [state, setState] = useState<State>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const ctrl = new AbortController();
    setState((s) => (s.status === "ready" ? { ...s, updating: true } : { status: "loading" }));
    api<JournalPage>(`/api/activity${query ? `?${query}` : ""}`, { signal: ctrl.signal })
      .then((data) => setState({ status: "ready", data, updating: false }))
      .catch((err) => {
        // сессию и отмену запроса обрабатывают выше; об отказе сервера сообщил слой запросов
        if (ctrl.signal.aborted || (err instanceof ApiError && err.code === "unauthenticated")) return;
        console.error(err);
        setState({ status: "error" });
      });
    return () => ctrl.abort();
  }, [query, attempt]);

  const retry = useCallback(() => setAttempt((n) => n + 1), []);
  return { state, retry };
}
