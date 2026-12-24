import { useCallback, useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { Link, useLocation } from "react-router";
import { useUser } from "../auth/AuthContext";
import { DeadlineTag } from "../assignments/DueDate";
import { t } from "../i18n";
import { formatDate } from "../shared/format";
import { Icon } from "../shared/ui/Icon";
import type { Notification } from "./types";
import { useNotifications } from "./useNotifications";
import "./bell.css";

const ITEMS = '[role="menuitem"]:not([disabled])';
const BADGE_MAX = 99;

/** Метка у строки: срок цветом статуса (просрочено, сегодня, осталось N дн.) или вид уведомления. */
function Tag({ n }: { n: Notification }) {
  if ((n.kind === "overdue" || n.kind === "due_soon") && n.deadline) return <DeadlineTag deadline={n.deadline} />;
  return <span className={`due-tag due-tag-${n.kind}`}>{t(`bell.kind.${n.kind}`)}</span>;
}

/**
 * Колокольчик в шапке левее меню пользователя: число на значке и выпадающий список.
 * Что именно в списке, решает сервер по роли. Клик по строке ведёт в карточку поручения.
 * Клавиатура как у меню пользователя: Enter, Space или ↓ открывают и ставят фокус на первую строку,
 * ↑ ↓ Home End ходят по строкам, Esc и Tab закрывают, после закрытия фокус на кнопке.
 */
export function Bell() {
  const { role } = useUser();
  const { pathname } = useLocation();
  const { data, refresh } = useNotifications(pathname);
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const menu = useRef<HTMLDivElement>(null);
  const menuId = useId();
  const headId = useId();
  const count = data?.count ?? 0;
  // исполнитель работает в «Мои поручения» (/my/:id), остальные — в «Поручения»
  const detailPath = (id: number) => (role === "executor" ? `/my/${id}` : `/assignments/${id}`);

  const close = useCallback((refocus = true) => {
    setOpen(false);
    if (refocus) button.current?.focus({ preventScroll: true });
  }, []);

  const items = () => [...(menu.current?.querySelectorAll<HTMLElement>(ITEMS) ?? [])];

  // страница сменилась (клик по строке): список закрыт, фокус остаётся там, куда его поставил переход
  useEffect(() => setOpen(false), [pathname]);

  useEffect(() => {
    if (!open) return;
    refresh(); // свежие данные в момент, когда на них смотрят
    (items()[0] ?? menu.current)?.focus();
    // клик вне списка закрывает его; если щёлкнули не по кнопке или полю, фокус возвращается на кнопку
    const onPointerDown = (e: PointerEvent) => {
      if (root.current?.contains(e.target as Node)) return;
      setOpen(false);
      window.setTimeout(() => {
        if (document.activeElement === document.body) button.current?.focus({ preventScroll: true });
      });
    };
    document.addEventListener("pointerdown", onPointerDown);
    return () => document.removeEventListener("pointerdown", onPointerDown);
    // refresh берёт актуальную функцию из ref, зависеть от неё не нужно
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  function onButtonKey(e: KeyboardEvent) {
    if (e.key === "ArrowDown" && !open) {
      e.preventDefault();
      setOpen(true);
    } else if (e.key === "Escape" && open) {
      e.preventDefault();
      close();
    }
  }

  function onMenuKey(e: KeyboardEvent) {
    const list = items();
    const at = list.indexOf(document.activeElement as HTMLElement);
    const move = (i: number) => {
      e.preventDefault();
      list[(i + list.length) % list.length]?.focus();
    };
    if (e.key === "Escape" || e.key === "Tab") {
      e.preventDefault();
      close();
    } else if (e.key === "ArrowDown") move(at + 1);
    else if (e.key === "ArrowUp") move(at - 1);
    else if (e.key === "Home") move(0);
    else if (e.key === "End") move(-1);
  }

  const shown = count > BADGE_MAX ? `${BADGE_MAX}+` : String(count);

  return (
    <div ref={root} className={open ? "bell-root bell-open" : "bell-root"}>
      <button
        ref={button}
        type="button"
        className="icon-button bell-button"
        aria-label={count > 0 ? t("bell.labelCount", { n: count }) : t("bell.label")}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => (open ? close() : setOpen(true))}
        onKeyDown={onButtonKey}
        data-testid="bell"
      >
        <Icon name="bell" />
        {count > 0 && (
          <span className="bell-badge" aria-hidden="true">
            {shown}
          </span>
        )}
      </button>
      <div id={menuId} ref={menu} className="bell-menu" role="menu" tabIndex={-1} aria-labelledby={headId} onKeyDown={onMenuKey}>
        <div id={headId} className="bell-head">
          {t("bell.title")}
        </div>
        {data && data.items.length === 0 && <p className="bell-empty">{t("bell.empty")}</p>}
        {data?.items.map((n) => (
          <Link
            key={`${n.kind}-${n.id}`}
            to={detailPath(n.id)}
            role="menuitem"
            tabIndex={-1}
            className="bell-item"
            onClick={() => setOpen(false)}
          >
            <span className="bell-item-head">
              <Tag n={n} />
              <span className="bell-number">{n.number}</span>
            </span>
            <span className="bell-item-title">{n.title}</span>
            <small className="bell-item-meta">
              {n.reason
                ? `${t("bell.reason")}: ${n.reason}`
                : [n.department, `${t("bell.due")} ${formatDate(n.dueOn)}`].filter(Boolean).join(" · ")}
            </small>
          </Link>
        ))}
      </div>
    </div>
  );
}
