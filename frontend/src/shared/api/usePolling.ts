import { useEffect, useRef } from "react";
import { useAuth } from "../../auth/AuthContext";
import { useToast } from "../toast/useToast";
import { errorText } from "./errorText";
import { api, ApiError } from "./http";

/** Как часто списки и карточки перечитываются сами (как дашборд и колокольчик). */
export const REFRESH_MS = 15_000;
const TIMEOUT_MS = 10_000; // зависший запрос не должен останавливать обновление

/** Одинаково ли содержимое: тогда состояние не меняем и строки не перерисовываются (не мигают). */
export const sameData = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/**
 * Тихое автообновление данных, которые уже загружены по path: раз в 15 секунд, пока вкладка браузера видна,
 * и сразу при возвращении в неё. Работает рядом с основной загрузкой хука и ничего не знает о его состоянии:
 * свежие данные отдаются в apply, а apply сам решает, что с ними делать (обычно: если изменились, заменить).
 *
 * - Без тостов об успехе. Об отказе сервера сообщается один раз, пока обновление снова не пройдёт; обрыв связи
 *   «Нет связи с сервером» показывает слой запросов, тоже один раз, как на дашборде. При сбое на экране остаются прежние данные.
 * - attempt меняется при каждой основной загрузке (смена фильтра, «Повторить», перечитывание после действия):
 *   тогда запрос в полёте отменяется, а отсчёт начинается заново. Устаревший ответ не затрёт свежий.
 * - Вкладка скрыта: запросов нет. Окна, введённое в них, прокрутка и фильтры не затрагиваются: меняются только данные.
 * - enabled = false: не опрашивать (например, архив, пока открыта другая вкладка).
 */
export function usePolling<T>(path: string, attempt: number, apply: (data: T) => void, enabled = true): void {
  const applyRef = useRef(apply);
  applyRef.current = apply;
  const { reload: reloadAuth } = useAuth();
  const reloadAuthRef = useRef(reloadAuth);
  reloadAuthRef.current = reloadAuth;
  const toast = useToast();
  const toastRef = useRef(toast);
  toastRef.current = toast;

  useEffect(() => {
    if (!enabled) return;
    const life = new AbortController();
    let timer: number | undefined;
    let reported = false;
    let running = false;

    const tick = async () => {
      window.clearTimeout(timer);
      if (life.signal.aborted || running || document.hidden) return; // скрытая вкладка продолжит по visibilitychange
      running = true;
      try {
        const signal = AbortSignal.any([life.signal, AbortSignal.timeout(TIMEOUT_MS)]);
        const next = await api<T>(path, { signal, quiet: true });
        if (life.signal.aborted) return;
        applyRef.current(next);
        reported = false;
      } catch (err) {
        if (life.signal.aborted) return;
        // 401 уводит на вход слой запросов; 403 — под этой cookie теперь другой пользователь
        if (err instanceof ApiError && err.status === 401) return;
        if (err instanceof ApiError && err.status === 403) {
          reloadAuthRef.current();
          return;
        }
        console.error(err);
        if (err instanceof ApiError && !reported) {
          reported = true;
          toastRef.current.error(errorText(err));
        }
      } finally {
        running = false;
      }
      // следующий запрос — только после ответа на предыдущий
      if (!life.signal.aborted) timer = window.setTimeout(tick, REFRESH_MS);
    };

    const onVisible = () => {
      if (!document.hidden) void tick();
    };
    document.addEventListener("visibilitychange", onVisible);
    timer = window.setTimeout(tick, REFRESH_MS);
    return () => {
      life.abort();
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, [path, attempt, enabled]);
}
