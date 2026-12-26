import { useId, useState, type CSSProperties } from "react";
import { t } from "../../i18n";
import { DateInput } from "./DateInput";
import { Icon } from "./Icon";
import "./filter-bar.css";
import "./data-table.css";

export interface ToolbarTab {
  id: string;
  label: string;
  count?: number;
}

export interface ToolbarFilter {
  id: string;
  label: string;
  value: string;
  /** Первый пункт — «все» с пустым значением. */
  options: { value: string; label: string }[];
  onChange: (value: string) => void;
}

export interface ToolbarDate {
  id: string;
  /** Короткая подпись при поле: «с» и «по». Полное имя для скринридера — подпись группы плюс эта. */
  label: string;
  /** ГГГГ-ММ-ДД или пусто. */
  value: string;
  min?: string;
  max?: string;
  onChange: (value: string) => void;
}

/**
 * Панель фильтров над таблицей: вкладки (если есть), под ними поля прямо на фоне страницы, без карточки.
 * Первый ряд — поиск и select-фильтры равными колонками (сколько полей, столько колонок, не больше пяти);
 * второй — одна линия «Срок: с [дата] по [дата]» и сразу после дат текстовая кнопка «Сбросить».
 * Кнопка видна только когда что-то задано (`canReset`); место под ней остаётся, поэтому ничего не прыгает.
 * Без периода (проекты) кнопка стоит в конце первого ряда.
 * На 768 колонок три, на телефоне видны поиск и «Фильтры (N)», остальное раскрывается.
 * Логику (адрес, отбор строк) ведёт страница; панель только рисует и сообщает об изменениях.
 * Вкладки — кнопки с aria-pressed: это переключатель вида одного списка.
 */
export function FilterBar({
  tabs,
  tab,
  onTab,
  tabsLabel,
  search,
  onSearch,
  searchPlaceholder,
  filters = [],
  dates = [],
  datesLabel,
  onReset,
  canReset = false,
}: {
  tabs?: ToolbarTab[];
  tab?: string;
  onTab?: (id: string) => void;
  tabsLabel?: string;
  search?: string;
  onSearch?: (value: string) => void;
  /** Подсказка в поле поиска; по умолчанию «Номер или суть». */
  searchPlaceholder?: string;
  filters?: ToolbarFilter[];
  /** Поля даты (период): «с» и «по» одной группой. */
  dates?: ToolbarDate[];
  /** Название группы дат («Срок», «Период»): видно над полями и читается скринридером. */
  datesLabel?: string;
  /** Сбросить поиск, фильтры и период (вкладка остаётся). */
  onReset?: () => void;
  /** Задано ли что-то, что можно сбросить: иначе кнопка неактивна. */
  canReset?: boolean;
}) {
  const searchId = useId();
  const moreId = useId();
  const [open, setOpen] = useState(false);
  const fields = (onSearch ? 1 : 0) + filters.length;
  // «Фильтры (N)» на телефоне: сколько условий задано помимо поиска, он виден всегда
  const active = filters.filter((f) => f.value).length + dates.filter((d) => d.value).length;
  const style = {
    "--filter-cols": Math.max(1, Math.min(fields, 5)),
    "--filter-cols-md": Math.max(1, Math.min(fields, 3)),
    // на трёх колонках поиск занимает лишние ячейки последнего ряда, чтобы не оставалось дыр
    "--search-span-md": fields > 3 ? 1 + ((3 - (fields % 3)) % 3) : 1,
  } as CSSProperties;
  const reset = onReset && (
    <button type="button" className={canReset ? "filter-reset" : "filter-reset filter-reset-off"} onClick={onReset}>
      <Icon name="close" />
      {t("list.reset")}
    </button>
  );
  const hasMore = filters.length > 0 || dates.length > 0;

  return (
    <div className="filter-bar-wrap">
      {tabs && (
        <div className="tabs" role="group" aria-label={tabsLabel}>
          {tabs.map((x) => (
            <button key={x.id} type="button" aria-pressed={x.id === tab} onClick={() => onTab?.(x.id)}>
              {x.label}
              {x.count !== undefined && <span className="tab-count">{x.count}</span>}
            </button>
          ))}
        </div>
      )}
      <div
        className={["filter-bar", open && "filter-bar-open", dates.length === 0 && "filter-bar-inline-reset"].filter(Boolean).join(" ")}
        style={style}
      >
        {onSearch && (
          <div className="list-search">
            <label className="sr-only" htmlFor={searchId}>
              {t("list.search")}
            </label>
            <Icon name="search" />
            <input
              id={searchId}
              type="search"
              value={search ?? ""}
              placeholder={searchPlaceholder ?? t("list.searchPlaceholder")}
              onChange={(e) => onSearch(e.target.value)}
            />
          </div>
        )}
        {hasMore && (
          <button
            type="button"
            className="button filter-toggle"
            aria-expanded={open}
            aria-controls={moreId}
            onClick={() => setOpen((v) => !v)}
          >
            {active > 0 ? t("list.filtersCount", { n: active }) : t("list.filters")}
          </button>
        )}
        <div id={moreId} className="filter-more">
          {filters.map((f) => (
            <label key={f.id} className="list-filter">
              <span className="sr-only">{f.label}</span>
              <select value={f.value} onChange={(e) => f.onChange(e.target.value)}>
                {f.options.map((o) => (
                  <option key={o.value} value={o.value}>
                    {o.label}
                  </option>
                ))}
              </select>
            </label>
          ))}
          {dates.length > 0 ? (
            <div className="filter-foot">
              <div className="list-period" role="group" aria-label={datesLabel}>
                {datesLabel && (
                  <span className="list-period-title" aria-hidden="true">
                    {datesLabel}
                  </span>
                )}
                {dates.map((d) => (
                  <label key={d.id} className="list-date">
                    <span>{d.label}</span>
                    <DateInput
                      aria-label={datesLabel ? `${datesLabel} ${d.label}` : d.label}
                      value={d.value}
                      min={d.min}
                      max={d.max}
                      onChange={(e) => d.onChange(e.target.value)}
                    />
                  </label>
                ))}
              </div>
              {reset}
            </div>
          ) : (
            reset
          )}
        </div>
      </div>
    </div>
  );
}
