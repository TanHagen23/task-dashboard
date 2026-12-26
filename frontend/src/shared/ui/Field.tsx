import { cloneElement, createContext, useContext, useId, type ReactElement, type ReactNode } from "react";

/** Ошибка формы, привязанная к полю: её даёт ModalForm, а подпись рисует само поле рядом с собой. */
export interface FormProblem {
  field?: string;
  text: string;
}

export const FormProblemContext = createContext<FormProblem | null>(null);

/**
 * Поле формы: подпись, элемент ввода и, если ошибка относится к нему, красная рамка и текст ошибки под полем.
 * Элементу ставятся data-field (по нему ModalForm находит поле и переводит на него фокус), aria-invalid и aria-describedby.
 * Подсказка под полем (`<p className="muted hint">`) остаётся отдельным абзацем, как и раньше.
 */
export function Field({
  name,
  label,
  children,
}: {
  name: string;
  label: ReactNode;
  children: ReactElement<Record<string, unknown>>;
}) {
  const problem = useContext(FormProblemContext);
  const errorId = useId();
  const invalid = problem?.field === name;
  return (
    <div className="field-wrap">
      <label className="field">
        {label}
        {cloneElement(children, {
          "data-field": name,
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
