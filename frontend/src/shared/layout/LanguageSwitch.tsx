import { useSyncExternalStore } from "react";
import { LOCALES, setLocale, t, useLocale, type Locale } from "../../i18n";
import { Icon } from "../ui/Icon";
import "./language-switch.css";

// Брейкпоинт тот же, что у выезжающего меню в app.css: до 820px переключатель живёт в меню пользователя.
const NARROW = "(max-width: 820px)";

const subscribe = (cb: () => void) => {
  const mq = window.matchMedia(NARROW);
  mq.addEventListener("change", cb);
  return () => mq.removeEventListener("change", cb);
};

/** Узкий ли экран. Нужен, чтобы в меню пользователя не было скрытых пунктов: их ломали бы стрелки на клавиатуре. */
export function useNarrowScreen(): boolean {
  return useSyncExternalStore(
    subscribe,
    () => window.matchMedia(NARROW).matches,
    () => false,
  );
}

// У таджикского код BCP 47 — tg: скринридер читает подпись нужным голосом.
const htmlLang = (l: Locale) => (l === "tj" ? "tg" : "ru");

// После смены языка дерево страниц пересоздаётся (App: LocaleBoundary), фокус возвращаем туда, где он был.
function refocus(selector: string) {
  window.setTimeout(() => document.querySelector<HTMLElement>(selector)?.focus({ preventScroll: true }), 50);
}

/** РУ / ТҶ в шапке рядом с меню пользователя (на узком экране скрыт, там пункты в меню пользователя). */
export function LanguageSwitch({ className }: { className?: string }) {
  const locale = useLocale();
  return (
    <div className={className ? `lang-switch ${className}` : "lang-switch"} role="group" aria-label={t("lang.label")}>
      {LOCALES.map((l) => (
        <button
          key={l}
          type="button"
          lang={htmlLang(l)}
          data-lang={l}
          aria-pressed={l === locale}
          aria-label={t(`lang.${l}`)}
          title={t(`lang.${l}`)}
          onClick={() => {
            if (l === locale) return;
            setLocale(l);
            refocus(`.lang-switch [data-lang="${l}"]`);
          }}
        >
          {t(`lang.${l}Short`)}
        </button>
      ))}
    </div>
  );
}

/** Пункты выбора языка внутри меню пользователя (role="menuitem": те же клавиши, что у «Выйти»). */
export function LanguageMenuItems() {
  const locale = useLocale();
  return (
    <div role="group" aria-label={t("lang.label")} className="user-menu-group">
      {LOCALES.map((l) => (
        <button
          key={l}
          type="button"
          role="menuitem"
          tabIndex={-1}
          lang={htmlLang(l)}
          data-lang={l}
          aria-current={l === locale ? "true" : undefined}
          className="user-menu-item user-menu-lang"
          onClick={() => {
            if (l !== locale) {
              setLocale(l);
              refocus('[data-testid="account"]');
            }
          }}
        >
          <span className="user-menu-lang-mark" aria-hidden="true">
            {l === locale && <Icon name="check" />}
          </span>
          <span>{t(`lang.${l}`)}</span>
        </button>
      ))}
    </div>
  );
}
