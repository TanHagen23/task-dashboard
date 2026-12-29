import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "./http";
import { markShownInline, useInModal } from "./inlineErrors";
import { sameData, usePolling } from "./usePolling";

export type State<T> = { status: "loading" } | { status: "error"; code?: string } | { status: "ready"; data: T };

// Загрузка по GET с состояниями «грузится / ошибка / готово».
// retry показывает «Загрузка…», reload обновляет данные тихо, не убирая их с экрана (после действия).
// live: true — карточки и списки без фильтров на сервере сами обновляются раз в 15 секунд (usePolling), если данные изменились.
export function useApi<T>(path: string, { live = false }: { live?: boolean } = {}): State<T> & { retry: () => void; reload: () => void } {
  const [state, setState] = useState<State<T>>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);
  const silent = useRef(false);
  // внутри окна ошибку загрузки показывает само окно (ErrorState), тост её не дублирует
  const inModal = useRef(useInModal());

  useEffect(() => {
    const ctrl = new AbortController();
    if (!silent.current) setState({ status: "loading" });
    silent.current = false;
    api<T>(path, { signal: ctrl.signal })
      .then((data) => setState({ status: "ready", data }))
      .catch((err) => {
        // истёкшая сессия — штатный случай: AuthProvider уже уводит на вход
        if (ctrl.signal.aborted || (err instanceof ApiError && err.code === "unauthenticated")) return;
        console.error(err);
        if (inModal.current) markShownInline(err);
        setState({ status: "error", code: err instanceof ApiError ? err.code : undefined });
      });
    return () => ctrl.abort();
  }, [path, attempt]);

  usePolling<T>(path, attempt, (data) => setState((s) => (s.status === "ready" && sameData(s.data, data) ? s : { status: "ready", data })), live);

  const retry = useCallback(() => setAttempt((n) => n + 1), []);
  const reload = useCallback(() => {
    silent.current = true;
    setAttempt((n) => n + 1);
  }, []);
  return { ...state, retry, reload };
}
