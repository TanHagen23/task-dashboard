import { useId } from "react";
import { t } from "../../i18n";
import { Icon } from "./Icon";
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
  label: string;
  /** ГГГГ-ММ-ДД или пусто. */
  value: string;
  min?: string;
  max?: string;
  onChange: (value: string) => void;
}

/**
 * Панель над таблицей: вкладки слева, поиск и фильтры справа. Всё работает вместе:
 * страница сама отбирает строки по вкладке, поиску и фильтрам (обычно через параметры адреса).
 * Вкладки — кнопки с aria-pressed: это переключатель вида одного списка.
 */
export function ListToolbar({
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
}: {
  tabs?: ToolbarTab[];
  tab?: string;
  onTab?: (id: string) => void;
  tabsLabel?: string;
  search?: string;
  onSearch?: (value: string) => void;
  /** Подсказка в поле поиска; по умолчанию «Номер или суть поручения». */
  searchPlaceholder?: string;
  filters?: ToolbarFilter[];
  /** Поля даты (период): подпись видна, чтобы было ясно, какая из дат «с», а какая «по». */
  dates?: ToolbarDate[];
  /** Название группы дат для скринридера («Период»). */
  datesLabel?: string;
}) {
  const searchId = useId();
  return (
    <div className="list-toolbar">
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
      <div className="list-toolbar-filters">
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
        {dates.length > 0 && (
          // обе даты одной группой: при нехватке места переносятся вместе, а не по одной
          <div className="list-period" role="group" aria-label={datesLabel}>
            {dates.map((d) => (
              <label key={d.id} className="list-date">
                <span>{d.label}</span>
                <input
                  type="date"
                  value={d.value}
                  min={d.min}
                  max={d.max}
                  onChange={(e) => d.onChange(e.target.value)}
                />
              </label>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
