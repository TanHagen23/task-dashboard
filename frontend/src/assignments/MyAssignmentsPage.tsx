import { useState } from "react";
import { Link } from "react-router";
import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { errorText } from "../shared/api/errorText";
import { useApi } from "../shared/api/useApi";
import { useToast } from "../shared/toast/useToast";
import { DataTable } from "../shared/ui/DataTable";
import { ListToolbar } from "../shared/ui/ListToolbar";
import { Loaded } from "../shared/ui/Loaded";
import { EmptyState, NoMatchState } from "../shared/ui/State";
import { Page } from "../shared/layout/Page";
import { acceptAssignment } from "./api";
import { assignmentColumns, matches, RowActions, useListParams } from "./AssignmentList";
import { DueDate } from "./DueDate";
import type { Assignment, AssignmentListItem } from "./types";

const detailPath = (id: number) => `/my/${id}`;
const TABS = ["all", "review"] as const;

// Список исполнителя: только свои поручения, без архивных. Отдел один, поэтому без колонки и фильтра отдела.
export function MyAssignmentsPage() {
  const { department } = useUser();
  const list = useApi<{ items: AssignmentListItem[] }>("/api/my/assignments");
  const view = useListParams(TABS);

  return (
    <Page
      title={t("myAssignments.title")}
      subtitle={department ? `${t("myAssignments.department")}: ${department}` : undefined}
    >
      <Loaded query={list}>
        {({ items }) => {
          const all = items.filter((a) => matches(a, view.query, ""));
          const review = all.filter((a) => a.status === "in_review");
          const rows = view.tab === "review" ? review : all;
          const empty = view.query ? (
            <NoMatchState onReset={view.reset} />
          ) : view.tab === "review" ? (
            <EmptyState inline title={t("emptyState.myReview.title")} hint={t("emptyState.myReview.hint")} />
          ) : (
            <EmptyState inline title={t("emptyState.myAssignments.title")} hint={t("emptyState.myAssignments.hint")} />
          );
          return (
            <>
              {items
                .filter((a) => a.status === "new")
                .map((a) => (
                  <NewAssignmentBanner key={a.id} assignment={a} onAccepted={list.reload} />
                ))}
              <ListToolbar
                tabsLabel={t("assignmentsPage.tabsLabel")}
                tabs={[
                  { id: "all", label: t("assignmentsPage.tabAll"), count: all.length },
                  { id: "review", label: t("assignmentsPage.tabReview"), count: review.length },
                ]}
                tab={view.tab}
                onTab={view.setTab}
                search={view.query}
                onSearch={view.setQuery}
              />
              <DataTable
                label={t("myAssignments.title")}
                rows={rows}
                rowKey={(a) => a.id}
                rowHref={(a) => detailPath(a.id)}
                rowClassName={(a) => (a.status === "new" ? "row-new" : undefined)}
                empty={empty}
                columns={assignmentColumns({
                  detailPath,
                  department: false,
                  evidence: false,
                  actions: (a) => <RowActions a={a} detailPath={detailPath} onChanged={list.reload} />,
                })}
              />
              <p className="muted">{t("myAssignments.footnote")}</p>
            </>
          );
        }}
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
            · {t("myAssignments.dueShort")}{" "}
          </span>
          <DueDate a={a} layout="inline" />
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
