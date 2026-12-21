import { t } from "../../i18n";
import { APP_VERSION } from "../version";

// Подвал каждой страницы внутри меню. К низу экрана его прижимает .shell (app.css).
export function Footer() {
  const parts = [t("footer.edition"), t("footer.copyright"), t("footer.version", { v: APP_VERSION })];
  return (
    <footer className="footer">
      <span className="footer-org">{t("footer.org")}</span>
      {parts.map((part) => (
        <span key={part}>{part}</span>
      ))}
    </footer>
  );
}
