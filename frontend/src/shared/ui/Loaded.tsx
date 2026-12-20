import type { ReactNode } from "react";
import { t } from "../../i18n";
import type { State } from "../api/useApi";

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
  if (query.status === "loading") return <p className="muted">{t("common.loading")}</p>;
  if (query.status === "error" && notFound && query.code === "not_found") {
    return (
      <div className="card state-card" role="alert">
        <p className="alert">{notFound}</p>
      </div>
    );
  }
  if (query.status === "error") {
    return (
      <div className="card state-card" role="alert">
        <p className="alert">{t("common.loadError")}</p>
        <button type="button" className="button" onClick={query.retry}>
          {t("common.retry")}
        </button>
      </div>
    );
  }
  return <>{children(query.data)}</>;
}
