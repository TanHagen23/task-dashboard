import { t } from "../../i18n";
import "./data-table.css";

/**
 * Постраничный вывод под таблицей: «Показано 26–50 из 133», кнопки «Назад» и «Вперёд», номер страницы.
 * Страницы нумеруются с 1. Одной страницы или пустого списка достаточно без кнопок: показывается только счёт.
 */
export function Pagination({
  page,
  pageSize,
  total,
  onPage,
}: {
  page: number;
  pageSize: number;
  total: number;
  onPage: (page: number) => void;
}) {
  if (total === 0) return null;
  const pages = Math.ceil(total / pageSize);
  const from = Math.min((page - 1) * pageSize + 1, total);
  const to = Math.min(page * pageSize, total);
  return (
    <nav className="pagination" aria-label={t("list.pagesLabel")}>
      <span className="muted">{t("list.shown", { from, to, total })}</span>
      {pages > 1 && (
        <div className="pagination-buttons">
          <button type="button" className="button" disabled={page <= 1} onClick={() => onPage(page - 1)}>
            {t("list.prev")}
          </button>
          <span className="muted" aria-current="page">
            {t("list.pageOf", { page, pages })}
          </span>
          <button type="button" className="button" disabled={page >= pages} onClick={() => onPage(page + 1)}>
            {t("list.next")}
          </button>
        </div>
      )}
    </nav>
  );
}
