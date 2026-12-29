import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "./http";
import { sameData, usePolling } from "./usePolling";

export type KeptState<T> =
  | { status: "loading" }
  | { status: "error"; code?: string }
  | { status: "ready"; data: T; updating: boolean };

/**
 * Загрузка по GET для списков с фильтрами на сервере. Путь вместе со строкой запроса («/api/assignments?status=new»).
 * При смене фильтра прежние данные остаются на экране (updating), пока грузятся новые: панель с полем поиска
 * не пропадает, ввод не теряет фокус. Так же устроен журнал. Состояние «Загрузка» только до первого ответа.
 * reload и retry перечитывают тот же путь (после действия и по кнопке «Повторить»).
 * Список сам обновляется раз в 15 секунд (usePolling): тихо, без тостов об успехе и без «updating»; если данные не изменились,
 * состояние остаётся прежним и строки не перерисовываются. live: false отключает обновление.
 */
export function useKeptApi<T>(path: string, { live = true }: { live?: boolean } = {}): KeptState<T> & { retry: () => void; reload: () => void } {
  const [state, setState] = useState<KeptState<T>>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const ctrl = new AbortController();
    setState((s) => (s.status === "ready" ? { ...s, updating: true } : { status: "loading" }));
    api<T>(path, { signal: ctrl.signal })
      .then((data) => setState({ status: "ready", data, updating: false }))
      .catch((err) => {
        // сессию и отмену запроса обрабатывают выше; об отказе сервера сообщил слой запросов
        if (ctrl.signal.aborted || (err instanceof ApiError && err.code === "unauthenticated")) return;
        console.error(err);
        setState({ status: "error", code: err instanceof ApiError ? err.code : undefined });
      });
    return () => ctrl.abort();
  }, [path, attempt]);

  usePolling<T>(
    path,
    attempt,
    (data) => setState((s) => (s.status === "ready" && !s.updating && sameData(s.data, data) ? s : { status: "ready", data, updating: false })),
    live,
  );

  const refresh = useCallback(() => setAttempt((n) => n + 1), []);
  return { ...state, retry: refresh, reload: refresh };
}
