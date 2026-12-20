import { useState } from "react";
import { Link } from "react-router";
import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { errorText } from "../shared/api/errorText";
import { useApi } from "../shared/api/useApi";
import { formatDate } from "../shared/format";
import { useToast } from "../shared/toast/useToast";
import { Loaded } from "../shared/ui/Loaded";
import { Page } from "../shared/layout/Page";
import { acceptAssignment } from "./api";
import { AssignmentTable } from "./AssignmentTable";
import type { Assignment } from "./types";

const detailPath = (id: number) => `/my/${id}`;

export function MyAssignmentsPage() {
  const { department } = useUser();
  const list = useApi<{ items: Assignment[] }>("/api/my/assignments");

  return (
    <Page
      title={t("myAssignments.title")}
      subtitle={department ? `${t("myAssignments.responsible")}: ${department}` : undefined}
    >
      <Loaded query={list}>
        {({ items }) => (
          <>
            {items
              .filter((a) => a.status === "new")
              .map((a) => (
                <NewAssignmentBanner key={a.id} assignment={a} onAccepted={list.reload} />
              ))}
            {items.length === 0 ? (
              <p className="card muted">{t("assignment.empty")}</p>
            ) : (
              <AssignmentTable
                items={items}
                showAssignee={false}
                detailPath={detailPath}
                highlightNew
                extraColumn={{
                  header: "",
                  render: (a) => (
                    <Link className="button" to={detailPath(a.id)}>
                      {a.status === "new" || a.status === "in_progress" ? t("action.updateStatus") : t("action.open")}
                    </Link>
                  ),
                }}
              />
            )}
            <p className="muted">{t("myAssignments.footnote")}</p>
          </>
        )}
      </Loaded>
    </Page>
  );
}

// Новое поручение отдельной полосой сверху, как на макете: одна кнопка «Принято».
function NewAssignmentBanner({ assignment: a, onAccepted }: { assignment: Assignment; onAccepted: () => void }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const toast = useToast();

  async function accept() {
    setBusy(true);
    setError("");
    try {
      await acceptAssignment(a.id);
      toast.success(t("toast.accepted"));
      onAccepted();
    } catch (err) {
      setError(errorText(err));
      onAccepted(); // статус мог измениться: показываем актуальный
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="banner">
      <div>
        <p className="banner-text">
          <strong>{t("myAssignments.newFromChief")}:</strong>{" "}
          <Link to={detailPath(a.id)}>{a.title}</Link>
          <span className="muted">
            {" "}
            · {t("myAssignments.dueShort")} {formatDate(a.dueOn)}
          </span>
        </p>
        {error && (
          <p className="alert" role="alert">
            {error}
          </p>
        )}
      </div>
      <button type="button" className="button button-primary" onClick={accept} disabled={busy}>
        {busy ? t("action.sending") : t("action.accept")}
      </button>
    </div>
  );
}
