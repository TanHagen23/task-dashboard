import { useCallback, useEffect, useRef, useState } from "react";
import { useAuth } from "../auth/AuthContext";
import { errorText } from "../shared/api/errorText";
import { api, ApiError } from "../shared/api/http";
import { useToast } from "../shared/toast/useToast";
import type { Dashboard } from "./types";

const REFRESH_MS = 15_000;
const TIMEOUT_MS = 10_000; // зависший запрос не должен останавливать обновление

// Загружает дашборд и обновляет его без перезагрузки страницы.
// При сбое обновления прежние данные остаются на экране, а failed = true.
export function useDashboard() {
  const [data, setData] = useState<Dashboard | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const { reload } = useAuth();
  const toast = useToast();
  // тост об отказе сервера — один раз, пока обновление снова не пройдёт (обрыв связи слой запросов сообщает сам)
  const reported = useRef(false);

  useEffect(() => {
    const ctrl = new AbortController();
    let timer: number | undefined;

    const load = async () => {
      try {
        const signal = AbortSignal.any([ctrl.signal, AbortSignal.timeout(TIMEOUT_MS)]);
        const next = await api<Dashboard>("/api/dashboard", { signal, quiet: true });
        if (ctrl.signal.aborted) return;
        setData(next);
        setFailed(false);
        reported.current = false;
      } catch (err) {
        if (ctrl.signal.aborted) return;
        // 401: AuthProvider уже уводит на вход
        if (err instanceof ApiError && err.status === 401) return;
        // 403: под этой cookie теперь другой пользователь — перечитываем, кто вошёл
        if (err instanceof ApiError && err.status === 403) return reload();
        console.error(err);
        setFailed(true);
        if (err instanceof ApiError && !reported.current) {
          reported.current = true;
          toast.error(errorText(err));
        }
      }
      // следующий запрос — только после ответа на предыдущий
      timer = window.setTimeout(load, REFRESH_MS);
    };
    void load();

    return () => {
      ctrl.abort();
      window.clearTimeout(timer);
    };
  }, [attempt, reload, toast]);

  const retry = useCallback(() => {
    setFailed(false);
    setAttempt((n) => n + 1);
  }, []);

  return { data, failed, retry };
}
