import { useParams } from "react-router";
import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { formatDateTime } from "../shared/format";
import { Page } from "../shared/layout/Page";
import { Accordion } from "../shared/ui/Accordion";
import { Loaded } from "../shared/ui/Loaded";
import { eventLines } from "./events";
import { ActiveBadge, RoleBadge } from "./parts";
import type { UserDetail, UserEvent } from "./types";
import { UserDialogs } from "./UserDialogs";
import { useUserActions } from "./useUserActions";
import "../assignments/assignments.css";
import "./users.css";

// Страница пользователя: поля и история действий над этой учётной записью. Это единственное место, где администратор
// видит журнал (общий «Журнал» у него закрыт). Пароля и его хеша здесь нет.
export function UserDetailPage() {
  const { id } = useParams();
  const me = useUser();
  const detail = useApi<UserDetail>(`/api/users/${Number(id)}`);
  const actions = useUserActions(detail.reload);
  const u = detail.status === "ready" ? detail.data : null;
  const allowed = (c: UserDetail["allowed"][number]) => u?.allowed.includes(c) ?? false;

  const buttons = u && (
    <>
      {allowed("user_edit") && (
        <button type="button" className="button button-primary" aria-haspopup="dialog" onClick={() => actions.open("edit", u)}>
          {t("action.edit")}
        </button>
      )}
      {allowed("user_reset_password") && (
        <button type="button" className="button" aria-haspopup="dialog" onClick={() => actions.open("password", u)}>
          {t("rowAction.resetPassword")}
        </button>
      )}
      {allowed("user_disable") && (
        <button type="button" className="button" aria-haspopup="dialog" onClick={() => actions.open("disable", u)}>
          {t("rowAction.disable")}
        </button>
      )}
      {allowed("user_enable") && (
        <button type="button" className="button" onClick={() => void actions.enable(u)}>
          {t("rowAction.enable")}
        </button>
      )}
    </>
  );

  return (
    <Page
      width="medium"
      back={{ to: "/users", label: t("users.back") }}
      title={u?.fullName}
      tabTitle={u?.fullName}
      subtitle={u?.login}
      actions={buttons}
    >
      <Loaded query={detail} notFound={t("users.notFound")}>
        {(d) => (
          <div className="detail-grid">
            <div className="detail-column">
              <section className="card">
                <h2>{t("users.info")}</h2>
                <dl className="fields">
                  <dt>{t("users.login")}</dt>
                  <dd className="user-login">{d.login}</dd>
                  <dt>{t("users.role")}</dt>
                  <dd>
                    <RoleBadge role={d.role} />
                  </dd>
                  <dt>{t("users.department")}</dt>
                  <dd>{d.department ?? <span className="muted">—</span>}</dd>
                  <dt>{t("users.status")}</dt>
                  <dd>
                    <ActiveBadge active={d.active} />
                  </dd>
                  {d.disabledAt && (
                    <>
                      <dt>{t("users.disabledAt")}</dt>
                      <dd>{formatDateTime(d.disabledAt)}</dd>
                    </>
                  )}
                  <dt>{t("users.createdAt")}</dt>
                  <dd>{formatDateTime(d.createdAt)}</dd>
                </dl>
              </section>
            </div>
            <div className="detail-column">
              <Accordion icon="history" title={t("users.history")} count={d.history.length} defaultOpen>
                <History events={d.history} />
              </Accordion>
            </div>
          </div>
        )}
      </Loaded>
      <UserDialogs
        dialog={actions.dialog}
        departments={u?.departments ?? []}
        selfId={me.id}
        onClose={actions.close}
        onChanged={detail.reload}
      />
    </Page>
  );
}

function History({ events }: { events: UserEvent[] }) {
  if (events.length === 0) return <p className="muted">{t("users.historyEmpty")}</p>;
  return (
    <ol className="history">
      {[...events].reverse().map((e) => (
        <li key={e.id}>
          <p className="muted meta">
            {formatDateTime(e.at)} · {e.actor}
          </p>
          <p>{t(`users.event.${e.action}`)}</p>
          {eventLines(e).map((line) => (
            <p key={line} className="muted">
              {line}
            </p>
          ))}
        </li>
      ))}
    </ol>
  );
}
