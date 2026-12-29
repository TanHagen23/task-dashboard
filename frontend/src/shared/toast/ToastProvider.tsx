import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { t, useLocale } from "../../i18n";
import { errorText } from "../api/errorText";
import { setApiNoticeHandler } from "../api/http";
import { isShownInline } from "../api/inlineErrors";
import { ToastContext, type ToastKind, type Toasts } from "./useToast";
import "./toast.css";

const DURATION_MS: Record<ToastKind, number> = { success: 4000, info: 4000, error: 7000 };
const MAX_TOASTS = 5;
const LEAVE_FALLBACK_MS = 400; // если animationend не придёт, тост всё равно уберётся

interface Item {
  id: number;
  kind: ToastKind;
  text: string;
  /** Тот же текст пришёл снова: таймер начинается заново, новый тост не добавляется. */
  repeat: number;
  leaving: boolean;
}

// Для скринридера: текст кладётся в заранее существующую живую область, так его объявят наверняка.
interface Announcement {
  id: number;
  text: string;
}

const reducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

// Стоит на корне приложения, выше роутера: тост переживает переход на другую страницу.
export function ToastProvider({ children }: { children: ReactNode }) {
  useLocale(); // подписи области тостов и кнопки «закрыть» меняются вместе с языком
  const [items, setItems] = useState<Item[]>([]);
  const [polite, setPolite] = useState<Announcement | null>(null);
  const [assertive, setAssertive] = useState<Announcement | null>(null);
  const nextId = useRef(1);
  const offline = useRef(false);

  const show = useCallback((kind: ToastKind, text: string) => {
    const id = nextId.current++;
    setItems((list) => {
      const same = list.find((i) => !i.leaving && i.kind === kind && i.text === text);
      if (same) return list.map((i) => (i === same ? { ...i, repeat: i.repeat + 1 } : i));
      return [{ id, kind, text, repeat: 0, leaving: false }, ...list].slice(0, MAX_TOASTS); // новые сверху
    });
    (kind === "error" ? setAssertive : setPolite)({ id, text });
  }, []);

  const remove = useCallback((id: number) => setItems((list) => list.filter((i) => i.id !== id)), []);

  const dismiss = useCallback(
    (id: number) => {
      if (reducedMotion()) return remove(id);
      setItems((list) => list.map((i) => (i.id === id ? { ...i, leaving: true } : i)));
      window.setTimeout(() => remove(id), LEAVE_FALLBACK_MS);
    },
    [remove],
  );

  // Ошибки сервера и связь — из любого запроса. «Нет связи» один раз, до первого ответа сервера.
  useEffect(() => {
    setApiNoticeHandler((notice) => {
      if (notice.type === "online") {
        offline.current = false;
      } else if (notice.type === "offline") {
        if (!offline.current) show("error", t("toast.offline"));
        offline.current = true;
      } else {
        // Ошибку, которую открытое окно уже показало у себя, тостом не дублируем (иначе он закрывает заголовок и крестик).
        // Окно помечает её в catch (микрозадача), поэтому решение откладываем на такт.
        const { error } = notice;
        window.setTimeout(() => {
          if (!isShownInline(error)) show("error", errorText(error));
        }, 0);
      }
    });
    return () => setApiNoticeHandler(() => {});
  }, [show]);

  const toasts = useMemo<Toasts>(
    () => ({
      success: (text) => show("success", text),
      error: (text) => show("error", text),
      info: (text) => show("info", text),
    }),
    [show],
  );

  return (
    <ToastContext.Provider value={toasts}>
      {children}
      {/* в body, а не в #root: открытое окно делает приложение inert, а тосты должны оставаться видны и слышны */}
      {createPortal(
        <>
          <ol className="toasts" aria-label={t("toast.region")}>
            {items.map((item) => (
              <ToastItem key={item.id} item={item} dismiss={dismiss} remove={remove} />
            ))}
          </ol>
          <div className="sr-only" role="status" aria-live="polite">
            {polite && <p key={polite.id}>{polite.text}</p>}
          </div>
          <div className="sr-only" role="alert" aria-live="assertive">
            {assertive && <p key={assertive.id}>{assertive.text}</p>}
          </div>
        </>,
        document.body,
      )}
    </ToastContext.Provider>
  );
}

function ToastItem({
  item,
  dismiss,
  remove,
}: {
  item: Item;
  dismiss: (id: number) => void;
  remove: (id: number) => void;
}) {
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const remaining = useRef(DURATION_MS[item.kind]);
  const { id, kind, repeat, leaving } = item;

  // повтор того же текста — полный срок заново (эффект объявлен раньше таймера и срабатывает первым)
  useEffect(() => {
    remaining.current = DURATION_MS[kind];
  }, [repeat, kind]);

  // Таймер идёт, пока на тост не навели мышь и не перешли в него с клавиатуры.
  // При остановке запоминаем, сколько осталось.
  useEffect(() => {
    if (hovered || focused || leaving) return;
    const startedAt = Date.now();
    const timer = window.setTimeout(() => dismiss(id), Math.max(remaining.current, 0));
    return () => {
      window.clearTimeout(timer);
      remaining.current -= Date.now() - startedAt;
    };
  }, [hovered, focused, leaving, repeat, id, dismiss]);

  return (
    <li
      className={`toast toast-${kind}${leaving ? " toast-leaving" : ""}`}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      onFocus={() => setFocused(true)}
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) setFocused(false);
      }}
      onAnimationEnd={(e) => {
        if (leaving && e.animationName === "toast-out") remove(id);
      }}
    >
      <p className="toast-text">{item.text}</p>
      <button type="button" className="icon-button" aria-label={t("toast.close")} onClick={() => dismiss(id)}>
        <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">
          <path d="M4 4l8 8M12 4l-8 8" />
        </svg>
      </button>
    </li>
  );
}
