import { createContext, useContext } from "react";

// Ошибка сервера, уже показанная на месте (внутри открытого окна), тостом не дублируется:
// тост закрывал бы в окне заголовок и крестик. Решает слой тостов (ToastProvider), а метку ставит тот,
// кто показал ошибку: ModalForm или запрос данных внутри окна (useApi). Централизованно, в формах ничего делать не нужно.
const shown = new WeakSet<object>();

export function markShownInline(err: unknown): void {
  if (err && typeof err === "object") shown.add(err);
}

export function isShownInline(err: unknown): boolean {
  return !!err && typeof err === "object" && shown.has(err);
}

/** Истина внутри открытого окна (Modal): ошибки запросов данных показывает само окно. */
export const InModalContext = createContext(false);

export function useInModal(): boolean {
  return useContext(InModalContext);
}
