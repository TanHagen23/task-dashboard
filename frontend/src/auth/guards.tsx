import type { ReactNode } from "react";
import { Link, Navigate, useLocation } from "react-router";
import { t } from "../i18n";
import { CenterScreen } from "../shared/layout/CenterScreen";
import { ErrorState, LoadingState, NoticeState } from "../shared/ui/State";
import { useAuth, useUser } from "./AuthContext";
import { homePath, type Role } from "./roles";

export function SessionGate({ children }: { children: ReactNode }) {
  const { state, reload } = useAuth();
  if (state.status === "loading") {
    return (
      <CenterScreen>
        <LoadingState />
      </CenterScreen>
    );
  }
  if (state.status === "unavailable") {
    return (
      <CenterScreen>
        <ErrorState title={t("common.serverUnavailable")} hint={t("common.serverUnavailableHint")} onRetry={reload} />
      </CenterScreen>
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
      <NoticeState
        icon="lock"
        title={t("access.denied")}
        hint={t("access.deniedHint")}
        action={
          <Link className="button" to={homePath(user.role)}>
            {t("access.goHome")}
          </Link>
        }
      />
    );
  }
  return children;
}

export function HomeRedirect() {
  const user = useUser();
  return <Navigate to={homePath(user.role)} replace />;
}
