import { useId, useState, type ReactNode } from "react";
import { Icon, type IconName } from "./Icon";
import "./accordion.css";

/**
 * Сворачиваемый блок-карточка: значок, заголовок, число записей («История · 6») и стрелка справа.
 * Вся шапка — одна кнопка (aria-expanded, aria-controls), Enter и Space работают сами.
 * Свёрнутое содержимое недоступно ни Tab, ни скринридеру (inert). Высота — по содержимому.
 * Подходит для истории в любой карточке (поручения, проекты).
 */
export function Accordion({
  icon,
  title,
  count,
  defaultOpen = false,
  children,
}: {
  icon: IconName;
  title: string;
  count?: number;
  defaultOpen?: boolean;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(defaultOpen);
  const buttonId = useId();
  const panelId = useId();
  return (
    <section className={open ? "card accordion accordion-open" : "card accordion"}>
      <h2 className="accordion-heading">
        <button
          id={buttonId}
          type="button"
          className="accordion-toggle"
          aria-expanded={open}
          aria-controls={panelId}
          onClick={() => setOpen((v) => !v)}
        >
          <span className="accordion-icon">
            <Icon name={icon} />
          </span>
          <span className="accordion-title">
            {title}
            {count !== undefined && <span className="accordion-count"> · {count}</span>}
          </span>
          <span className="accordion-chevron">
            <Icon name="chevron" />
          </span>
        </button>
      </h2>
      <div id={panelId} role="region" aria-labelledby={buttonId} className="accordion-panel" inert={!open || undefined}>
        <div className="accordion-clip">
          <div className="accordion-body">{children}</div>
        </div>
      </div>
    </section>
  );
}
