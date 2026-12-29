import type { ReactNode } from "react";
import { t } from "../../i18n";
import { LanguageSwitch } from "./LanguageSwitch";
import { useDocumentTitle } from "./useDocumentTitle";

// Экран без меню на всю страницу: вход, «страница не найдена», сервер недоступен.
// Название приложения сверху, содержимое в колонке одной ширины, пометка про демо-данные снизу.
export function CenterScreen({ title, children }: { title?: string; children: ReactNode }) {
  useDocumentTitle(title);
  return (
    <main className="center-screen">
      <LanguageSwitch className="center-lang" />
      <div className="center-brand">
        <h1>{t("app.title")}</h1>
        <p className="muted">{t("app.org")}</p>
      </div>
      <div className="center-body">{children}</div>
      <span className="sample-badge">{t("app.sampleBadge")}</span>
    </main>
  );
}
