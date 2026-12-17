import { Component, type ErrorInfo, type ReactNode } from "react";
import { t } from "../../i18n";

// Ошибка отрисовки не должна оставлять пустой экран.
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(error, info.componentStack);
  }

  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <div className="card state-card" role="alert">
        <h2>{t("error.title")}</h2>
        <p className="muted">{t("error.text")}</p>
        <button type="button" className="button" onClick={() => window.location.reload()}>
          {t("error.reload")}
        </button>
      </div>
    );
  }
}
