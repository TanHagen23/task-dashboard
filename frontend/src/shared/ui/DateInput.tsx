import type { InputHTMLAttributes } from "react";
import { t } from "../../i18n";

/**
 * Поле даты. Значение всегда ГГГГ-ММ-ДД (как у `<input type="date">`), язык ru, подсказка формата в `title`.
 * Где поле пустое и браузер не рисует маску на русском, формат стоит ещё и текстом рядом (`dateHint` в форме).
 * Свой `<input type="date">` в страницах не писать: брать это поле.
 */
export function DateInput(props: Omit<InputHTMLAttributes<HTMLInputElement>, "type" | "lang">) {
  return <input title={t("form.dateFormat")} {...props} type="date" lang="ru" />;
}
