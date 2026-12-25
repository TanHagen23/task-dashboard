import { Component, type ErrorInfo, type ReactNode } from "react";
import { t } from "../../i18n";
import { ErrorState } from "./State";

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
      <ErrorState
        title={t("error.title")}
        hint={t("error.text")}
        action={
          <button type="button" className="button" onClick={() => window.location.reload()}>
            {t("error.reload")}
          </button>
        }
      />
    );
  }
}
