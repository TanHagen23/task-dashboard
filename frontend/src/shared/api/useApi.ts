import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "./http";

type State<T> = { status: "loading" } | { status: "error" } | { status: "ready"; data: T };

// Загрузка по GET с состояниями «грузится / ошибка / готово» и повтором.
export function useApi<T>(path: string): State<T> & { retry: () => void } {
  const [state, setState] = useState<State<T>>({ status: "loading" });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const ctrl = new AbortController();
    setState({ status: "loading" });
    api<T>(path, { signal: ctrl.signal })
      .then((data) => setState({ status: "ready", data }))
      .catch((err) => {
        // истёкшая сессия — штатный случай: AuthProvider уже уводит на вход
        if (ctrl.signal.aborted || (err instanceof ApiError && err.code === "unauthenticated")) return;
        console.error(err);
        setState({ status: "error" });
      });
    return () => ctrl.abort();
  }, [path, attempt]);

  const retry = useCallback(() => setAttempt((n) => n + 1), []);
  return { ...state, retry };
}
