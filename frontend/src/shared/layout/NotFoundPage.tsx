import { Link } from "react-router";
import { useAuth } from "../../auth/AuthContext";
import { homePath } from "../../auth/roles";
import { t } from "../../i18n";
import { NoticeState } from "../ui/State";
import { CenterScreen } from "./CenterScreen";

// Любой адрес, которого нет в приложении. Кнопка ведёт в свой раздел, а без входа — на страницу входа.
export function NotFoundPage() {
  const { state } = useAuth();
  const signedIn = state.status === "authenticated";
  return (
    <CenterScreen title={t("notFound.title")}>
      <NoticeState
        icon="compass"
        title={t("notFound.title")}
        hint={t("notFound.hint")}
        action={
          <Link className="button button-primary" to={signedIn ? homePath(state.user.role) : "/login"}>
            {signedIn ? t("notFound.toHome") : t("notFound.toLogin")}
          </Link>
        }
      />
    </CenterScreen>
  );
}
