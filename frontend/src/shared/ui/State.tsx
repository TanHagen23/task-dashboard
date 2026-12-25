import type { ReactNode } from "react";
import { t } from "../../i18n";
import { Icon, type IconName } from "./Icon";
import "./state.css";

// Единые состояния страниц и таблиц: загрузка, ошибка, пусто, «нет доступа», «не найдено».
// Всегда одно и то же: значок, заголовок, подсказка и, если есть что сделать, кнопка.

function StatePanel({
  icon,
  title,
  hint,
  action,
  tone,
  inline,
  role,
}: {
  icon: IconName;
  title: string;
  hint?: string;
  action?: ReactNode;
  tone?: "error";
  /** Без рамки и фона: внутри ячейки таблицы или всплывающего списка. */
  inline?: boolean;
  role?: "alert" | "status";
}) {
  const className = ["state", tone && `state-${tone}`, inline && "state-inline"].filter(Boolean).join(" ");
  return (
    <div className={className} role={role}>
      <span className="state-icon">
        <Icon name={icon} />
      </span>
      <h2>{title}</h2>
      {hint && <p className="state-hint">{hint}</p>}
      {action && <div className="state-action">{action}</div>}
    </div>
  );
}

/** Пока данные грузятся. Не мигает на быстрых ответах: показывается с небольшой задержкой (state.css). */
export function LoadingState({ inline }: { inline?: boolean }) {
  return (
    <div className={inline ? "state state-loading state-inline" : "state state-loading"} role="status">
      <span className="spinner" aria-hidden="true" />
      <span className="state-hint">{t("common.loading")}</span>
    </div>
  );
}

/** Не удалось загрузить: с кнопкой «Повторить», если её можно нажать. */
export function ErrorState({
  title = t("common.loadError"),
  hint = t("common.loadErrorHint"),
  onRetry,
  action,
}: {
  title?: string;
  hint?: string;
  onRetry?: () => void;
  action?: ReactNode;
}) {
  return (
    <StatePanel
      icon="alert"
      tone="error"
      role="alert"
      title={title}
      hint={hint}
      action={
        action ??
        (onRetry && (
          <button type="button" className="button" onClick={onRetry}>
            {t("common.retry")}
          </button>
        ))
      }
    />
  );
}

/** Пустой список или таблица: что здесь будет и, если можно, что сделать. */
export function EmptyState({
  title,
  hint,
  action,
  icon = "inbox",
  inline,
}: {
  title: string;
  hint?: string;
  action?: ReactNode;
  icon?: IconName;
  inline?: boolean;
}) {
  return <StatePanel icon={icon} title={title} hint={hint} action={action} inline={inline} />;
}

/** Ничего не нашлось по поиску или фильтру: подсказка и кнопка «Сбросить». */
export function NoMatchState({ onReset }: { onReset: () => void }) {
  return (
    <EmptyState
      inline
      icon="search"
      title={t("emptyState.noMatch.title")}
      hint={t("emptyState.noMatch.hint")}
      action={
        <button type="button" className="button" onClick={onReset}>
          {t("list.reset")}
        </button>
      }
    />
  );
}

/** Нет прав на раздел, страница не найдена и другие «остановки» с понятным выходом. */
export function NoticeState({ icon, title, hint, action }: { icon: IconName; title: string; hint?: string; action?: ReactNode }) {
  return <StatePanel icon={icon} title={title} hint={hint} action={action} role="alert" />;
}
