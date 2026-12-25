import { useEffect } from "react";
import { t } from "../../i18n";

/** Заголовок вкладки браузера: «Страница · Дашборд руководителя». Без названия страницы — только название приложения. */
export function documentTitle(page?: string): string {
  return page ? `${page} · ${t("app.title")}` : t("app.title");
}

/** Ставит заголовок вкладки на время, пока страница на экране. */
export function useDocumentTitle(page?: string) {
  useEffect(() => {
    document.title = documentTitle(page);
  }, [page]);
}
