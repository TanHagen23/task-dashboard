import { useState } from "react";
import { useSearchParams } from "react-router";
import { useUser } from "../auth/AuthContext";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Loaded } from "../shared/ui/Loaded";
import { Modal } from "../shared/ui/Modal";
import { Page } from "../shared/layout/Page";
import { AssignmentTable } from "./AssignmentTable";
import { NewAssignmentForm } from "./NewAssignmentForm";
import type { Assignment } from "./types";

const detailPath = (id: number) => `/assignments/${id}`;

export function AssignmentsPage() {
  const { role } = useUser();
  const list = useApi<{ items: Assignment[] }>("/api/assignments");
  const [params, setParams] = useSearchParams();
  const review = params.get("tab") === "review";
  const [creating, setCreating] = useState(false);

  // создаёт только помощник; сервер проверяет роль сам
  const newButton =
    role === "assistant" ? (
      <button type="button" className="button button-primary" aria-haspopup="dialog" onClick={() => setCreating(true)}>
        {t("action.newAssignment")}
      </button>
    ) : undefined;

  return (
    <Page title={t("nav.assignments")} actions={newButton}>
      <Loaded query={list}>
        {({ items }) => {
          const inReview = items.filter((a) => a.status === "in_review");
          const shown = review ? inReview : items;
          return (
            <>
              <div className="tabs" role="tablist" aria-label={t("assignmentsPage.tabsLabel")}>
                <button type="button" role="tab" aria-selected={!review} onClick={() => setParams({})}>
                  {t("assignmentsPage.tabAll")} <span className="tab-count">{items.length}</span>
                </button>
                <button type="button" role="tab" aria-selected={review} onClick={() => setParams({ tab: "review" })}>
                  {t("assignmentsPage.tabReview")} <span className="tab-count">{inReview.length}</span>
                </button>
              </div>
              {shown.length === 0 ? (
                <p className="card muted">{review ? t("assignmentsPage.reviewEmpty") : t("assignment.empty")}</p>
              ) : (
                <AssignmentTable items={shown} showAssignee detailPath={detailPath} showEvidence={review} />
              )}
            </>
          );
        }}
      </Loaded>
      {role === "assistant" && (
        <Modal open={creating} title={t("newAssignment.title")} onClose={() => setCreating(false)}>
          <NewAssignmentForm
            onDone={() => {
              setCreating(false);
              list.reload();
            }}
            onCancel={() => setCreating(false)}
          />
        </Modal>
      )}
    </Page>
  );
}
