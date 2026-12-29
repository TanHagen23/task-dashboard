import { useCallback, useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { useAuth, useUser } from "../../auth/AuthContext";
import { t } from "../../i18n";
import { Icon } from "../ui/Icon";
import { LanguageMenuItems, useNarrowScreen } from "./LanguageSwitch";

const ITEMS = '[role="menuitem"]:not([disabled])';

/**
 * Меню пользователя справа в шапке: кнопка (имя, роль, аватар) и выпадающий список.
 * Клавиатура как у меню WAI-ARIA: Enter, Space или ↓ открывают и ставят фокус на первый пункт,
 * ↑ ↓ Home End ходят по пунктам, Esc и Tab закрывают. После закрытия фокус на кнопке.
 * Закрытое меню скрыто через visibility (app.css): в него не попасть ни Tab, ни скринридером.
 */
export function UserMenu() {
  const user = useUser();
  const { logout } = useAuth();
  const [open, setOpen] = useState(false);
  const leaving = useRef(false);
  const root = useRef<HTMLDivElement>(null);
  const button = useRef<HTMLButtonElement>(null);
  const menu = useRef<HTMLDivElement>(null);
  const menuId = useId();
  const headId = useId();
  const role = t(`role.${user.role}`);
  // до 820px переключатель языка не помещается в шапку и стоит в этом меню
  const narrow = useNarrowScreen();

  const close = useCallback(() => {
    setOpen(false);
    button.current?.focus({ preventScroll: true });
  }, []);

  const items = () => [...(menu.current?.querySelectorAll<HTMLElement>(ITEMS) ?? [])];

  useEffect(() => {
    if (!open) return;
    items()[0]?.focus();
    // клик вне меню закрывает его; если щёлкнули не по кнопке или полю, фокус возвращается на кнопку
    const onPointerDown = (e: PointerEvent) => {
      if (root.current?.contains(e.target as Node)) return;
      setOpen(false);
      window.setTimeout(() => {
        if (document.activeElement === document.body) button.current?.focus({ preventScroll: true });
      });
    };
    document.addEventListener("pointerdown", onPointerDown);
    return () => document.removeEventListener("pointerdown", onPointerDown);
  }, [open]);

  function onButtonKey(e: KeyboardEvent) {
    if (e.key === "ArrowDown" && !open) {
      e.preventDefault();
      setOpen(true);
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

  async function onLogout() {
    if (leaving.current) return;
    leaving.current = true;
    close();
    // тост об успехе даёт logout, об ошибке — слой запросов; после выхода шапки уже нет
    await logout();
    leaving.current = false;
  }

  return (
    <div ref={root} className={open ? "user-menu-root user-menu-open" : "user-menu-root"}>
      <button
        ref={button}
        type="button"
        className="user-menu-button"
        aria-label={t("userMenu.label", { name: user.fullName, role })}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        onClick={() => (open ? close() : setOpen(true))}
        onKeyDown={onButtonKey}
        data-testid="account"
      >
        {/* на узком экране имя и роль только в самом меню */}
        <span className="user-menu-who" aria-hidden="true">
          <strong>{user.fullName}</strong>
          <span>{role}</span>
        </span>
        <span className="avatar" aria-hidden="true">
          <Icon name="user" />
        </span>
      </button>
      <div id={menuId} ref={menu} className="user-menu" role="menu" aria-labelledby={headId} onKeyDown={onMenuKey}>
        <div id={headId} className="user-menu-head">
          <strong>{user.fullName}</strong>
          <span className="user-menu-role">{role}</span>
          <span className="muted">{user.login}</span>
        </div>
        <div className="user-menu-separator" role="separator" />
        {narrow && (
          <>
            <LanguageMenuItems />
            <div className="user-menu-separator" role="separator" />
          </>
        )}
        <button type="button" role="menuitem" tabIndex={-1} className="user-menu-item user-menu-logout" onClick={() => void onLogout()}>
          <Icon name="logout" />
          <span>{t("auth.logout")}</span>
        </button>
      </div>
    </div>
  );
}
