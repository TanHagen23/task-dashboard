import { useEffect, useRef, useState, type FormEvent } from "react";
import { Navigate, useLocation } from "react-router";
import { t, type MessageKey } from "../i18n";
import { markShownInline } from "../shared/api/inlineErrors";
import { ApiError } from "../shared/api/http";
import { CenterScreen } from "../shared/layout/CenterScreen";
import { FieldLabel } from "../shared/ui/Field";
import { fetchAuthOptions } from "./api";
import { useAuth } from "./AuthContext";
import { canOpen, homePath, type Role } from "./roles";

const quickRoles: Role[] = ["chief", "assistant", "executor", "admin"];

export function LoginPage() {
  const { state, login, devLogin } = useAuth();
  const location = useLocation();
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<MessageKey | null>(null);
  const [busy, setBusy] = useState(false);
  const [quick, setQuick] = useState(false);
  const passwordField = useRef<HTMLInputElement>(null);

  // Кнопки быстрого входа появляются, только если сервер запущен с APP_ENV=dev.
  useEffect(() => {
    fetchAuthOptions()
      .then((o) => setQuick(o.devLogin))
      .catch(() => setQuick(false));
  }, []);

  if (state.status === "authenticated") {
    const from = (location.state as { from?: string } | null)?.from;
    const role = state.user.role;
    return <Navigate to={from && canOpen(role, from) ? from : homePath(role)} replace />;
  }

  async function attempt(action: () => Promise<void>) {
    setBusy(true);
    setError(null);
    try {
      await action();
    } catch (err) {
      // ошибка показана под полем, тост её не повторяет
      markShownInline(err);
      const wrong = err instanceof ApiError && err.code === "invalid_credentials";
      const disabled = err instanceof ApiError && err.code === "account_disabled";
      const noUser = err instanceof ApiError && err.code === "no_such_user";
      setError(
        wrong ? "auth.invalidCredentials" : disabled ? "auth.accountDisabled" : noUser ? "auth.noSuchUser" : "auth.failed",
      );
      setBusy(false);
      if (wrong) {
        // неверный пароль: поле пустое и в фокусе, можно сразу набирать заново
        setPassword("");
        passwordField.current?.focus();
      }
    }
  }

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    void attempt(() => login(name.trim(), password));
  }

  return (
    <CenterScreen title={t("auth.title")}>
      <div className="card login-card">
        <form onSubmit={onSubmit}>
          <p className="muted hint">{t("form.requiredNote")}</p>
          {/* логин и пароль сервер требует оба; встроенное required здесь прежнее: пустую форму не отправляем */}
          <label className="field">
            <FieldLabel required>{t("auth.login")}</FieldLabel>
            <input name="login" autoComplete="username" required value={name} onChange={(e) => setName(e.target.value)} />
          </label>
          <label className="field">
            <FieldLabel required>{t("auth.password")}</FieldLabel>
            <input
              ref={passwordField}
              name="password"
              type="password"
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? "login-error" : undefined}
              autoComplete="current-password"
              required
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </label>
          {error && (
            <p id="login-error" className="alert" role="alert">
              {t(error)}
            </p>
          )}
          <button type="submit" className="button button-primary" disabled={busy}>
            {t("auth.signIn")}
          </button>
        </form>
        {quick && (
          <div className="quick-login" data-testid="quick-login">
            <span className="muted">{t("auth.quickLogin")}</span>
            {quickRoles.map((role) => (
              <button
                key={role}
                type="button"
                className="button"
                disabled={busy}
                onClick={() => void attempt(() => devLogin(role))}
              >
                {t(`role.${role}`)}
              </button>
            ))}
          </div>
        )}
      </div>
    </CenterScreen>
  );
}
