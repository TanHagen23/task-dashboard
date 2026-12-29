import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../shared/api/http";
import { sameData, usePolling } from "../shared/api/usePolling";
import type { JournalPage } from "./types";

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; data: JournalPage; updating: boolean };

/**
 * Страница журнала по строке запроса («action=…&page=2»). При смене фильтра или страницы прежняя таблица
 * остаётся на экране, пока грузится новая: панель с полем поиска не пропадает, ввод не теряет фокус.
 * Журнал сам обновляется раз в 15 секунд (usePolling): страница и фильтры те же, новые записи появляются сверху.
 */
export function useJournal(query: string) {
  const [state, setState] = useState<State>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);

  const path = `/api/activity${query ? `?${query}` : ""}`;

  useEffect(() => {
    const ctrl = new AbortController();
    setState((s) => (s.status === "ready" ? { ...s, updating: true } : { status: "loading" }));
    api<JournalPage>(path, { signal: ctrl.signal })
      .then((data) => setState({ status: "ready", data, updating: false }))
      .catch((err) => {
        // сессию и отмену запроса обрабатывают выше; об отказе сервера сообщил слой запросов
        if (ctrl.signal.aborted || (err instanceof ApiError && err.code === "unauthenticated")) return;
        console.error(err);
        setState({ status: "error" });
      });
    return () => ctrl.abort();
  }, [path, attempt]);

  usePolling<JournalPage>(path, attempt, (data) =>
    setState((s) => (s.status === "ready" && !s.updating && sameData(s.data, data) ? s : { status: "ready", data, updating: false })),
  );

  const retry = useCallback(() => setAttempt((n) => n + 1), []);
  return { state, retry };
}
