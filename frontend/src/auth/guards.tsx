import type { ReactNode } from "react";
import { Link, Navigate, useLocation } from "react-router";
import { t } from "../i18n";
import { useAuth, useUser } from "./AuthContext";
import { homePath, type Role } from "./roles";

export function SessionGate({ children }: { children: ReactNode }) {
  const { state, reload } = useAuth();
  if (state.status === "loading") {
    return <div className="center-screen muted">{t("common.loading")}</div>;
  }
  if (state.status === "unavailable") {
    return (
      <div className="center-screen">
        <p className="alert" role="alert">
          {t("common.serverUnavailable")}
        </p>
        <button type="button" className="button" onClick={reload}>
          {t("common.retry")}
        </button>
      </div>
    );
  }
  return children;
}

export function RequireAuth({ children }: { children: ReactNode }) {
  const { state } = useAuth();
  const location = useLocation();
  if (state.status !== "authenticated") {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }
  return children;
}

export function RequireRole({ roles, children }: { roles: readonly Role[]; children: ReactNode }) {
  const user = useUser();
  if (!roles.includes(user.role)) {
    return (
      <div className="card state-card" role="alert">
        <h2>{t("access.denied")}</h2>
        <Link className="button" to={homePath(user.role)}>
          {t("access.goHome")}
        </Link>
      </div>
    );
  }
  return children;
}

export function HomeRedirect() {
  const user = useUser();
  return <Navigate to={homePath(user.role)} replace />;
}
