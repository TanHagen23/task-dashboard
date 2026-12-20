import { createContext, useContext } from "react";

export type ToastKind = "success" | "error" | "info";

export interface Toasts {
  success: (text: string) => void;
  error: (text: string) => void;
  info: (text: string) => void;
}

export const ToastContext = createContext<Toasts | null>(null);

/**
 * Отклик на действие пользователя. Тексты только из словаря: toast.success(t("toast.created")).
 * Ошибки сервера и обрыв связи показываются сами (ToastProvider слушает shared/api/http),
 * вызывать error для них не нужно.
 */
export function useToast(): Toasts {
  const toasts = useContext(ToastContext);
  if (!toasts) throw new Error("useToast вне ToastProvider");
  return toasts;
}
