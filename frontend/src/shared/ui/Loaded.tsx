import type { ReactNode } from "react";
import type { State } from "../api/useApi";
import { ErrorState, LoadingState } from "./State";

// Общие состояния загрузки и ошибки для страниц со списками и карточками.
// notFound: текст для кода «not_found» (карточка удалённого или чужого поручения).
export function Loaded<T>({
  query,
  children,
  notFound,
}: {
  query: State<T> & { retry: () => void };
  children: (data: T) => ReactNode;
  notFound?: string;
}) {
  if (query.status === "loading") return <LoadingState />;
  if (query.status === "error" && notFound && query.code === "not_found") {
    return <ErrorState title={notFound} hint="" />;
  }
  if (query.status === "error") return <ErrorState onRetry={query.retry} />;
  return <>{children(query.data)}</>;
}
