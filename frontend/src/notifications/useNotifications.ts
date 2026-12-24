import { useEffect, useRef, useState } from "react";
import { useAuth } from "../auth/AuthContext";
import { api, ApiError, MUTATION_EVENT } from "../shared/api/http";
import type { Notifications } from "./types";

const REFRESH_MS = 15_000;
const TIMEOUT_MS = 10_000; // зависший запрос не должен останавливать обновление

/**
 * Уведомления для колокольчика. Обновляются тихо, без тостов: раз в 15 секунд, при возврате во вкладку,
 * при смене страницы и сразу после любого изменяющего запроса. При сбое прежний список остаётся на экране.
 * Считает сервер по роли пользователя из сессии.
 */
export function useNotifications(pathname: string) {
  const [data, setData] = useState<Notifications | null>(null);
  const { reload: reloadAuth } = useAuth();
  const reloadAuthRef = useRef(reloadAuth);
  reloadAuthRef.current = reloadAuth;
  const refreshRef = useRef<() => void>(() => {});

  useEffect(() => {
    const life = new AbortController();
    let current: AbortController | undefined;
    let timer: number | undefined;
    let seq = 0;

    const load = async () => {
      window.clearTimeout(timer);
      current?.abort(); // новый запрос заменяет прежний: устаревший ответ не перезапишет свежий
      const mine = ++seq;
      current = new AbortController();
      if (!document.hidden) {
        try {
          const signal = AbortSignal.any([life.signal, current.signal, AbortSignal.timeout(TIMEOUT_MS)]);
          const next = await api<Notifications>("/api/notifications", { signal, quiet: true });
          if (mine === seq) setData(next);
        } catch (err) {
          if (life.signal.aborted || mine !== seq) return;
          // 401 уводит на вход слой запросов; 403 — под этой cookie теперь другой пользователь
          if (err instanceof ApiError && err.status === 403) reloadAuthRef.current();
          else if (!(err instanceof ApiError && err.status === 401)) console.error(err);
        }
      }
      if (!life.signal.aborted && mine === seq) timer = window.setTimeout(load, REFRESH_MS);
    };

    const refresh = () => void load();
    refreshRef.current = refresh;
    const onVisible = () => {
      if (!document.hidden) void load();
    };
    document.addEventListener("visibilitychange", onVisible);
    window.addEventListener(MUTATION_EVENT, refresh);
    return () => {
      life.abort();
      current?.abort();
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", onVisible);
      window.removeEventListener(MUTATION_EVENT, refresh);
    };
  }, []);

  // первый запрос и обновление при каждой смене страницы
  useEffect(() => refreshRef.current(), [pathname]);

  return { data, refresh: () => refreshRef.current() };
}
