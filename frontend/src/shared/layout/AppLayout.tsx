import { NavLink, Outlet, useLocation } from "react-router";
import { useAuth, useUser } from "../../auth/AuthContext";
import { sectionsFor } from "../../auth/roles";
import { t } from "../../i18n";
import { ErrorBoundary } from "../ui/ErrorBoundary";

export function AppLayout() {
  const user = useUser();
  const { logout } = useAuth();
  const { pathname } = useLocation();
  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="brand">
          {t("app.title")}
          <small>{t("app.org")}</small>
          {/* пометка про данные живёт в меню, а не рядом с заголовком страницы */}
          <span className="sample-badge">{t("app.sampleBadge")}</span>
        </div>
        <nav className="nav" aria-label={t("nav.label")}>
          {sectionsFor(user.role).map((s) => (
            <NavLink key={s.path} to={s.path}>
              {t(s.label)}
            </NavLink>
          ))}
        </nav>
        <div className="account">
          <div data-testid="account">
            <strong>{user.fullName}</strong>
            <div className="muted">{t(`role.${user.role}`)}</div>
            {user.department && <div className="muted">{user.department}</div>}
          </div>
          <button type="button" className="button" onClick={() => void logout()}>
            {t("auth.logout")}
          </button>
        </div>
      </aside>
      <main className="content">
        {/* ключ по адресу: после ошибки переход в другой раздел работает */}
        <ErrorBoundary key={pathname}>
          <Outlet />
        </ErrorBoundary>
      </main>
    </div>
  );
}
