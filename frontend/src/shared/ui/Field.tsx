import { cloneElement, createContext, useContext, useId, useLayoutEffect, type ReactElement, type ReactNode } from "react";

/** Ошибка формы, привязанная к полю: её даёт ModalForm, а подпись рисует само поле рядом с собой. */
export interface FormProblem {
  field?: string;
  text: string;
}

export const FormProblemContext = createContext<FormProblem | null>(null);

/** Окно узнаёт, что в нём есть обязательные поля, и сам показывает строку «* — обязательное поле» (ModalForm). */
export const RequiredFieldsContext = createContext<(() => () => void) | null>(null);

/** Подпись поля; у обязательного после неё красная «*» (aria-hidden: скринридер читает aria-required у поля). */
export function FieldLabel({ children, required = false }: { children: ReactNode; required?: boolean }) {
  return (
    <span className="field-label">
      {children}
      {required && (
        <span className="required-mark" aria-hidden="true">
          *
        </span>
      )}
    </span>
  );
}

/**
 * Поле формы: подпись, элемент ввода и, если ошибка относится к нему, красная рамка и текст ошибки под полем.
 * Элементу ставятся data-field (по нему ModalForm находит поле и переводит на него фокус), aria-invalid и aria-describedby.
 * Подсказка под полем (`<p className="muted hint">`) остаётся отдельным абзацем, как и раньше.
 * `required` — поле обязательно для сервера: красная «*» после подписи и aria-required у поля (атрибут `required` не ставим,
 * чтобы не включать встроенные подсказки браузера: ошибку даёт сервер, под полем). Определять по правилам сервера, а не на глаз.
 * Исключение: форма сама подставила значение по умолчанию, которое человек обычно не вводит («Кто дал» при одном начальнике Службы,
 * статус «По плану» и 0% у нового проекта): звёздочки нет, `required` не передаётся, проверки сервера прежние.
 */
export function Field({
  name,
  label,
  required = false,
  children,
}: {
  name: string;
  label: ReactNode;
  required?: boolean;
  children: ReactElement<Record<string, unknown>>;
}) {
  const problem = useContext(FormProblemContext);
  const errorId = useId();
  const invalid = problem?.field === name;
  const register = useContext(RequiredFieldsContext);
  useLayoutEffect(() => (required ? register?.() : undefined), [required, register]);
  return (
    <div className="field-wrap">
      <label className="field">
        <FieldLabel required={required}>{label}</FieldLabel>
        {cloneElement(children, {
          "data-field": name,
          "aria-required": required ? "true" : undefined,
          "aria-invalid": invalid ? true : undefined,
          "aria-describedby": invalid ? errorId : undefined,
        })}
      </label>
      {invalid && (
        <p id={errorId} className="field-error" role="alert">
          {problem.text}
        </p>
      )}
    </div>
  );
}
