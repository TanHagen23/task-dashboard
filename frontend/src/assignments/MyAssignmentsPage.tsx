import { useState } from "react";
import { Link } from "react-router";
import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { errorText } from "../shared/api/errorText";
import { useApi } from "../shared/api/useApi";
import { useKeptApi } from "../shared/api/useKeptApi";
import { useToast } from "../shared/toast/useToast";
import { DataTable } from "../shared/ui/DataTable";
import { FilterBar, type ToolbarFilter } from "../shared/ui/FilterBar";
import { EmptyState, ErrorState, LoadingState, NoMatchState } from "../shared/ui/State";
import { Page } from "../shared/layout/Page";
import { acceptAssignment } from "./api";
import { assignmentColumns, optionsWith, periodDates, RowActions, statusFilter, useListParams, withQuery } from "./AssignmentList";
import { DueDate } from "./DueDate";
import type { Assignment, AssignmentListItem, ListFilters } from "./types";

const detailPath = (id: number) => `/my/${id}`;
const TABS = ["all", "review"] as const;

// Список исполнителя: только свои поручения, без архивных. Отдел и ответственный у него один, поэтому колонки отдела
// и фильтров по отделу и ответственному нет; остальное, как в «Поручениях»: статус, проект, срок с … по …, поиск.
// Фильтрует сервер, условия лежат в адресе и работают вместе с вкладкой.
export function MyAssignmentsPage() {
  const { department } = useUser();
  const view = useListParams(TABS);
  const list = useKeptApi<{ items: AssignmentListItem[] }>(withQuery("/api/my/assignments", view.query));
  // полоса «Новое поручение» не зависит от фильтров: новое нужно принять, даже если список отфильтрован
  const fresh = useKeptApi<{ items: AssignmentListItem[] }>("/api/my/assignments?status=new");
  const options = useApi<ListFilters>("/api/assignments/filters");
  const reload = () => {
    list.reload();
    fresh.reload();
  };

  const projects = options.status === "ready" ? options.data.projects : [];
  const filters: ToolbarFilter[] = [
    statusFilter(view),
    ...(projects.length > 0 || view.project
      ? [
          {
            id: "project",
            label: t("assignment.project"),
            value: view.project,
            options: optionsWith(t("list.allProjects"), projects.map((p) => ({ value: p, label: p })), view.project),
            onChange: view.setProject,
          },
        ]
      : []),
  ];

  const items = list.status === "ready" ? list.data.items : [];
  const review = items.filter((a) => a.status === "in_review");
  const rows = view.tab === "review" ? review : items;
  const empty = view.filtered ? (
    <NoMatchState onReset={view.reset} />
  ) : view.tab === "review" ? (
    <EmptyState inline title={t("emptyState.myReview.title")} hint={t("emptyState.myReview.hint")} />
  ) : (
    <EmptyState inline title={t("emptyState.myAssignments.title")} hint={t("emptyState.myAssignments.hint")} />
  );

  return (
    <Page
      title={t("myAssignments.title")}
      subtitle={department ? `${t("myAssignments.department")}: ${department}` : undefined}
    >
      {fresh.status === "ready" &&
        fresh.data.items.map((a) => <NewAssignmentBanner key={a.id} assignment={a} onAccepted={reload} />)}
      <FilterBar
        tabsLabel={t("assignmentsPage.tabsLabel")}
        tabs={[
          { id: "all", label: t("assignmentsPage.tabAll"), count: list.status === "ready" ? items.length : undefined },
          { id: "review", label: t("assignmentsPage.tabReview"), count: list.status === "ready" ? review.length : undefined },
        ]}
        tab={view.tab}
        onTab={view.setTab}
        search={view.typed}
        onSearch={view.setTyped}
        filters={filters}
        datesLabel={t("list.duePeriod")}
        dates={periodDates(view)}
        onReset={view.reset}
        canReset={view.filtered}
      />
      {list.status === "loading" && <LoadingState />}
      {list.status === "error" && <ErrorState onRetry={list.retry} />}
      {list.status === "ready" && (
        <div aria-busy={list.updating} className={list.updating ? "list-updating" : undefined}>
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
              actions: (a) => <RowActions a={a} detailPath={detailPath} onChanged={reload} />,
            })}
          />
        </div>
      )}
      <p className="muted">{t("myAssignments.footnote")}</p>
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
