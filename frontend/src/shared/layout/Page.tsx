import type { ReactNode } from "react";
import { Link } from "react-router";
import { useDocumentTitle } from "./useDocumentTitle";

// Каркас любой страницы внутри AppLayout: ширина контейнера, заголовок и ритм между блоками.
// wide — таблицы и дашборд (вся ширина), medium — карточка поручения, narrow — формы.
// Без title заголовок не выводится: карточка, пока данные грузятся, показывает только ссылку «назад».
// Заголовок вкладки браузера берётся из title; tabTitle задаёт его, когда он должен быть другим
// (карточка поручения: «ПР-2026-005», а не суть поручения).
export function Page({
  title,
  tabTitle,
  subtitle,
  actions,
  back,
  width = "wide",
  children,
}: {
  title?: string;
  tabTitle?: string;
  subtitle?: string;
  actions?: ReactNode;
  back?: { to: string; label: string };
  width?: "wide" | "medium" | "narrow";
  children: ReactNode;
}) {
  useDocumentTitle(tabTitle ?? title);
  return (
    <div className={`page page-${width}`}>
      {(back || title) && (
        <header className="page-header">
          {back && (
            <Link className="page-back" to={back.to}>
              ← {back.label}
            </Link>
          )}
          {title && (
            <div className="page-heading">
              <div>
                <h1>{title}</h1>
                {subtitle && <p className="page-subtitle">{subtitle}</p>}
              </div>
              {actions && <div className="page-actions">{actions}</div>}
            </div>
          )}
        </header>
      )}
      <div className="page-body">{children}</div>
    </div>
  );
}
