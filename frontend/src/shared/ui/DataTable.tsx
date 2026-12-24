import type { MouseEvent, ReactNode } from "react";
import { useNavigate } from "react-router";
import "./data-table.css";

/**
 * Колонка таблицы. Ширину и выравнивание задаёт класс (className) в CSS раздела,
 * а не стиль в разметке: так колонки одного вида одинаковы во всех списках.
 */
export interface Column<T> {
  key: string;
  header: string;
  cell: (row: T) => ReactNode;
  /** Подпись в узком виде (строки-карточки). null — без подписи (номер, суть, действия). По умолчанию header. */
  label?: string | null;
  className?: string;
}

/**
 * Список в виде таблицы: заголовки мелким капсом, компактные строки с тонкими разделителями,
 * всё внутри карточки. Если места меньше 760px (по ширине карточки, а не окна), строки
 * складываются в карточки с подписями. Подходит для поручений, проектов, отделов и журнала.
 *
 * rowHref: клик по строке открывает эту ссылку. Клики по ссылкам, кнопкам и полям внутри строки
 * строку не открывают. С клавиатуры строку открывает ссылка в ней (суть или «Открыть»):
 * своей остановки Tab у строки нет, чтобы не дублировать.
 */
export function DataTable<T>({
  rows,
  columns,
  rowKey,
  label,
  rowHref,
  rowClassName,
  empty,
}: {
  rows: T[];
  columns: Column<T>[];
  rowKey: (row: T) => string | number;
  /** Название таблицы для скринридера. */
  label: string;
  rowHref?: (row: T) => string | undefined;
  rowClassName?: (row: T) => string | undefined;
  /** Что показать, если строк нет. */
  empty?: ReactNode;
}) {
  const navigate = useNavigate();

  const open = (e: MouseEvent<HTMLTableRowElement>, row: T) => {
    const href = rowHref?.(row);
    if (!href) return;
    if ((e.target as HTMLElement).closest("a, button, input, select, textarea, label")) return;
    if (window.getSelection()?.toString()) return; // выделяли текст, а не открывали
    navigate(href);
  };

  return (
    <div className="card data-table-card">
      <table className="data-table" aria-label={label}>
        <thead>
          <tr>
            {columns.map((c) => (
              <th key={c.key} scope="col" className={c.className}>
                {c.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 && empty !== undefined && (
            <tr className="data-table-empty">
              <td colSpan={columns.length}>{empty}</td>
            </tr>
          )}
          {rows.map((row) => {
            const extra = rowClassName?.(row);
            const className = [rowHref?.(row) && "data-table-link", extra].filter(Boolean).join(" ") || undefined;
            return (
              <tr key={rowKey(row)} className={className} onClick={(e) => open(e, row)}>
                {columns.map((c) => {
                  const cellLabel = c.label === undefined ? c.header : c.label;
                  return (
                    <td key={c.key} className={c.className} data-label={cellLabel || undefined}>
                      {c.cell(row)}
                    </td>
                  );
                })}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
