import { useCallback, useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { t } from "../../i18n";
import { errorText } from "../api/errorText";
import { fieldOfError } from "../api/errorFields";
import { InModalContext, markShownInline } from "../api/inlineErrors";
import { useToast } from "../toast/useToast";
import { FormProblemContext, RequiredFieldsContext, type FormProblem } from "./Field";
import "./modal.css";

const FIELDS = 'input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled])';
const FOCUSABLE = `a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"]), ${FIELDS}`;

const reducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

/**
 * Окно поверх страницы. Содержимое монтируется при открытии и размонтируется после закрытия,
 * поэтому формы внутри каждый раз начинаются с чистого состояния.
 * Esc закрывает; клик по фону закрывает, только если в окне ещё ничего не вводили.
 */
export function Modal({
  open,
  title,
  onClose,
  size = "md",
  children,
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  size?: "sm" | "md";
  children: ReactNode;
}) {
  const [mounted, setMounted] = useState(open);
  const [leaving, setLeaving] = useState(false);

  // открыли — показываем; закрыли — доигрываем анимацию ухода и убираем
  if (open && (!mounted || leaving)) {
    setMounted(true);
    setLeaving(false);
  } else if (!open && mounted && !leaving) {
    if (reducedMotion()) setMounted(false);
    else setLeaving(true);
  }

  // если animationend не придёт (вкладка в фоне), окно всё равно уберётся
  useEffect(() => {
    if (!leaving) return;
    const timer = window.setTimeout(() => {
      setMounted(false);
      setLeaving(false);
    }, 400);
    return () => window.clearTimeout(timer);
  }, [leaving]);

  if (!mounted) return null;
  return createPortal(
    <ModalWindow
      title={title}
      size={size}
      leaving={leaving}
      onClose={onClose}
      onLeft={() => {
        setMounted(false);
        setLeaving(false);
      }}
    >
      {children}
    </ModalWindow>,
    document.body,
  );
}

function ModalWindow({
  title,
  size,
  leaving,
  onClose,
  onLeft,
  children,
}: {
  title: string;
  size: "sm" | "md";
  leaving: boolean;
  onClose: () => void;
  onLeft: () => void;
  children: ReactNode;
}) {
  const box = useRef<HTMLDivElement>(null);
  const titleId = useId();
  const dirty = useRef(false);
  const pressedOnBackdrop = useRef(false);
  const close = useRef(onClose);
  close.current = leaving ? () => {} : onClose;

  useEffect(() => {
    const opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const root = document.getElementById("root");
    // страница под окном недоступна ни мышью, ни клавиатурой, ни скринридеру
    root?.setAttribute("inert", "");
    document.documentElement.classList.add("modal-open");

    const el = box.current!;
    const first = el.querySelector<HTMLElement>("[data-autofocus]") ?? el.querySelector<HTMLElement>(FIELDS) ?? el;
    first.focus();

    // слушаем документ: фокус мог уйти из окна, например на кнопку, которая стала disabled
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        close.current();
        return;
      }
      if (e.key !== "Tab") return;
      const items = [...el.querySelectorAll<HTMLElement>(FOCUSABLE)].filter((i) => i.offsetParent !== null);
      if (items.length === 0) return e.preventDefault();
      const active = document.activeElement;
      const firstItem = items[0];
      const lastItem = items[items.length - 1];
      if (!el.contains(active)) {
        e.preventDefault();
        (e.shiftKey ? lastItem : firstItem).focus();
      } else if (e.shiftKey && (active === firstItem || active === el)) {
        e.preventDefault();
        lastItem.focus();
      } else if (!e.shiftKey && active === lastItem) {
        e.preventDefault();
        firstItem.focus();
      }
    };
    document.addEventListener("keydown", onKey);

    return () => {
      document.removeEventListener("keydown", onKey);
      root?.removeAttribute("inert");
      document.documentElement.classList.remove("modal-open");
      if (opener?.isConnected) opener.focus();
    };
  }, []);

  const markDirty = () => {
    dirty.current = true;
  };

  return (
    <div
      className={leaving ? "modal-layer modal-leaving" : "modal-layer"}
      onMouseDown={(e) => {
        pressedOnBackdrop.current = e.target === e.currentTarget;
      }}
      onClick={(e) => {
        // нажали и отпустили на фоне (не выделение текста, начатое в окне), и ничего не введено
        if (pressedOnBackdrop.current && e.target === e.currentTarget && !dirty.current) close.current();
      }}
      onAnimationEnd={(e) => {
        if (leaving && e.target === e.currentTarget) onLeft();
      }}
    >
      <div
        ref={box}
        className={`modal modal-${size}`}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        onInput={markDirty}
        onChange={markDirty}
      >
        <header className="modal-header">
          <h2 id={titleId}>{title}</h2>
          <button type="button" className="icon-button" aria-label={t("modal.close")} onClick={() => close.current()}>
            <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">
              <path d="M4 4l8 8M12 4l-8 8" />
            </svg>
          </button>
        </header>
        <InModalContext.Provider value={true}>{children}</InModalContext.Provider>
      </div>
    </div>
  );
}

/**
 * Форма в окне: отправка блокируется на время запроса, ошибка — только внутри окна,
 * после успеха — тост, затем onDone (закрыть окно и обновить данные).
 * Тост об ошибке не показывается: окно помечает ошибку сервера как показанную (markShownInline), слой тостов её пропускает.
 * Обрыв связи остаётся тостом. validate — своя проверка до запроса: вернула текст — запрос не уходит, текст в окне.
 * Ошибка, которую можно отнести к полю (validate вернула {field, text} или код ответа есть в shared/api/errorFields),
 * показывается под этим полем (компонент Field), поле получает красную рамку, aria-invalid и aria-describedby,
 * а фокус переходит на него. Остальные ошибки — абзацем внизу окна, фокус возвращается на кнопку отправки.
 */
export function ModalForm({
  submitLabel,
  success,
  onSubmit,
  validate,
  onDone,
  onFailed,
  onCancel,
  focusCancel = false,
  children,
}: {
  submitLabel: string;
  /** Текст тоста об успехе; функция получает ответ сервера (например, номер нового поручения). */
  success: string | ((result: never) => string);
  onSubmit: () => Promise<unknown>;
  /** Проверка полей до отправки: текст ошибки, ошибка с именем поля (`Field name`) или null. */
  validate?: () => string | FormProblem | null;
  onDone: () => void;
  /** После отказа: например перечитать карточку, статус мог измениться у другого пользователя. */
  onFailed?: () => void;
  onCancel: () => void;
  /** Окно-подтверждение без полей: фокус на «Отмена», а не на необратимом действии. */
  focusCancel?: boolean;
  children: ReactNode;
}) {
  const [busy, setBusy] = useState(false);
  // новый объект на каждую ошибку: фокус переводится и когда текст тот же, что в прошлый раз
  const [problem, setProblem] = useState<FormProblem | null>(null);
  // сколько в окне обязательных полей (их регистрирует Field): если есть, под заголовком строка «* — обязательное поле»
  const [requiredCount, setRequiredCount] = useState(0);
  const registerRequired = useCallback(() => {
    setRequiredCount((n) => n + 1);
    return () => setRequiredCount((n) => n - 1);
  }, []);
  const toast = useToast();
  const form = useRef<HTMLFormElement>(null);
  const submitButton = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!problem) return;
    const field = problem.field ? form.current?.querySelector<HTMLElement>(`[data-field="${problem.field}"]`) : null;
    (field ?? submitButton.current)?.focus();
  }, [problem]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (busy) return;
    const invalid = validate?.();
    if (invalid) {
      setProblem(typeof invalid === "string" ? { text: invalid } : { ...invalid });
      return;
    }
    setBusy(true);
    setProblem(null);
    let result: unknown;
    try {
      result = await onSubmit();
    } catch (err) {
      markShownInline(err);
      setProblem({ field: fieldOfError(err, form.current), text: errorText(err) });
      setBusy(false);
      onFailed?.();
      return;
    }
    // действие уже выполнено на сервере: что бы ни случилось дальше (текст тоста, перечитывание), это не «ошибка действия»,
    // иначе окно скажет «не удалось», и человек отправит форму второй раз (дубль поручения)
    try {
      toast.success(typeof success === "function" ? (success as (r: unknown) => string)(result) : success);
    } catch (err) {
      console.error(err);
    }
    onDone(); // busy не снимаем: окно закрывается, повторно отправить нельзя
  }

  // noValidate: сообщения о пустых полях даёт сервер, на русском и в одном стиле
  return (
    <form ref={form} className="modal-form" onSubmit={submit} noValidate>
      <div className="modal-body">
        {requiredCount > 0 && <p className="muted hint required-note">{t("form.requiredNote")}</p>}
        <RequiredFieldsContext.Provider value={registerRequired}>
          <FormProblemContext.Provider value={problem}>{children}</FormProblemContext.Provider>
        </RequiredFieldsContext.Provider>
        {problem && !problem.field && (
          <p className="alert" role="alert">
            {problem.text}
          </p>
        )}
      </div>
      <footer className="modal-footer">
        <button type="button" className="button" onClick={onCancel} data-autofocus={focusCancel || undefined}>
          {t("action.cancel")}
        </button>
        <button ref={submitButton} type="submit" className="button button-primary" disabled={busy}>
          {busy ? t("action.sending") : submitLabel}
        </button>
      </footer>
    </form>
  );
}
