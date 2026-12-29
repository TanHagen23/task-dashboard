import { useEffect, useRef, useState, type RefObject } from "react";
import { NavLink, Outlet, useLocation } from "react-router";
import { useUser } from "../../auth/AuthContext";
import { Bell } from "../../notifications/Bell";
import { sectionsFor } from "../../auth/roles";
import { t } from "../../i18n";
import { ErrorBoundary } from "../ui/ErrorBoundary";
import { Icon } from "../ui/Icon";
import { Footer } from "./Footer";
import { LanguageSwitch } from "./LanguageSwitch";
import { UserMenu } from "./UserMenu";

const FOCUSABLE = "a[href], button:not([disabled])";

/**
 * Каркас всех страниц после входа: меню слева, справа шапка, страница и подвал.
 * На узком экране (до 820px, см. app.css) меню прячется и выезжает по кнопке в шапке.
 */
export function AppLayout() {
  const { pathname } = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);
  const burger = useRef<HTMLButtonElement>(null);
  const menu = useRef<HTMLElement>(null);
  const closeMenu = () => setMenuOpen(false);

  useMenuPanel(menuOpen, closeMenu, menu, burger);

  return (
    <div className={menuOpen ? "layout layout-menu-open" : "layout"}>
      {/* первая остановка Tab на любой странице: мимо меню сразу к содержимому */}
      <a
        className="skip-link"
        href="#content"
        onClick={(e) => {
          e.preventDefault();
          document.getElementById("content")?.focus();
        }}
      >
        {t("nav.skipToContent")}
      </a>
      <aside id="app-menu" ref={menu} className="sidebar">
        <div className="sidebar-head">
          <div className="brand">
            {t("app.title")}
            <small>{t("app.org")}</small>
          </div>
          <button type="button" className="icon-button sidebar-close" aria-label={t("nav.closeMenu")} onClick={closeMenu}>
            <Icon name="close" />
          </button>
        </div>
        <SideNav onNavigate={closeMenu} />
      </aside>
      <div className="menu-backdrop" aria-hidden="true" onClick={closeMenu} />
      {/* пока меню открыто поверх, страница под ним недоступна ни мышью, ни клавиатурой */}
      <div className="shell" inert={menuOpen || undefined}>
        <Topbar menuOpen={menuOpen} burger={burger} onMenu={() => setMenuOpen(true)} />
        <main id="content" className="content" tabIndex={-1}>
          {/* ключ по адресу: после ошибки переход в другой раздел работает */}
          <ErrorBoundary key={pathname}>
            <Outlet />
          </ErrorBoundary>
        </main>
        <Footer />
      </div>
    </div>
  );
}

function SideNav({ onNavigate }: { onNavigate: () => void }) {
  const user = useUser();
  return (
    <nav className="nav" aria-label={t("nav.label")}>
      {sectionsFor(user.role).map((s) => (
        <NavLink key={s.path} to={s.path} onClick={onNavigate}>
          <Icon name={s.icon} />
          <span>{t(s.label)}</span>
        </NavLink>
      ))}
    </nav>
  );
}

function Topbar({
  menuOpen,
  burger,
  onMenu,
}: {
  menuOpen: boolean;
  burger: RefObject<HTMLButtonElement | null>;
  onMenu: () => void;
}) {
  const { role } = useUser();
  return (
    <header className="topbar">
      <button
        ref={burger}
        type="button"
        className="icon-button topbar-burger"
        aria-label={t("nav.openMenu")}
        aria-controls="app-menu"
        aria-expanded={menuOpen}
        onClick={onMenu}
      >
        <Icon name="menu" />
      </button>
      {/* пометка про данные живёт в шапке, а не рядом с заголовком страницы */}
      <span className="sample-badge">{t("app.sampleBadge")}</span>
      <div className="topbar-end">
        {/* у администратора поручений нет, и колокольчик ему не нужен (сервер отвечает ему 403) */}
        {role !== "admin" && <Bell />}
        <LanguageSwitch />
        <UserMenu />
      </div>
    </header>
  );
}

/**
 * Выезжающее меню: фокус переходит в него и не выходит наружу, Esc закрывает,
 * после закрытия фокус возвращается на кнопку меню. Клик по фону закрывает (.menu-backdrop).
 */
function useMenuPanel(
  open: boolean,
  close: () => void,
  menu: RefObject<HTMLElement | null>,
  burger: RefObject<HTMLButtonElement | null>,
) {
  const closeRef = useRef(close);
  closeRef.current = close;

  useEffect(() => {
    if (!open) return;
    const panel = menu.current!;
    const opener = burger.current;
    document.documentElement.classList.add("drawer-open");
    (panel.querySelector<HTMLElement>("a.active") ?? panel.querySelector<HTMLElement>(FOCUSABLE))?.focus();

    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        closeRef.current();
        return;
      }
      if (e.key !== "Tab") return;
      const items = [...panel.querySelectorAll<HTMLElement>(FOCUSABLE)];
      const first = items[0];
      const last = items[items.length - 1];
      const active = document.activeElement;
      if (!panel.contains(active) || (e.shiftKey && active === first) || (!e.shiftKey && active === last)) {
        e.preventDefault();
        (e.shiftKey ? last : first).focus();
      }
    };
    // окно стало широким: меню снова стоит слева, а страница не должна остаться недоступной
    const onResize = () => {
      if (opener && opener.offsetParent === null) closeRef.current();
    };
    document.addEventListener("keydown", onKey);
    window.addEventListener("resize", onResize);
    return () => {
      document.removeEventListener("keydown", onKey);
      window.removeEventListener("resize", onResize);
      document.documentElement.classList.remove("drawer-open");
      if (opener?.offsetParent) opener.focus();
    };
  }, [open, menu, burger]);
}
