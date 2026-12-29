import { useState } from "react";
import { Link, useParams } from "react-router";
import { assignmentColumns } from "../assignments/AssignmentList";
import { DueDate } from "../assignments/DueDate";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { formatDate, formatDateTime } from "../shared/format";
import { Page } from "../shared/layout/Page";
import { Accordion } from "../shared/ui/Accordion";
import { DataTable } from "../shared/ui/DataTable";
import { Icon } from "../shared/ui/Icon";
import { Loaded } from "../shared/ui/Loaded";
import { Modal } from "../shared/ui/Modal";
import { EmptyState } from "../shared/ui/State";
import { describeChange } from "./changes";
import { ProjectForm } from "./ProjectForm";
import { contractFull, ProjectProgress, ProjectStatusBadge, responsibleOf } from "./parts";
import type { ProjectDetail, ProjectEvent } from "./types";
import "../assignments/assignments.css";
import "./projects.css";

const assignmentPath = (id: number) => `/assignments/${id}`;

// Карточка проекта для начальника Службы и помощника: поля, полоса исполнения, связанные поручения
// и свёрнутая история изменений. «Изменить» в шапке — по allowed от сервера (сервер проверит роль заново).
export function ProjectDetailPage() {
  const { id } = useParams();
  const detail = useApi<ProjectDetail>(`/api/projects/${Number(id)}`, { live: true });
  const loaded = detail.status === "ready" ? detail.data : null;

  return (
    <Page
      width="medium"
      back={{ to: "/projects", label: t("project.back") }}
      title={loaded?.name}
      subtitle={loaded ? `${loaded.partner} · ${contractFull(loaded)}` : undefined}
      actions={loaded && <ProjectActions project={loaded} onChanged={detail.reload} />}
    >
      <Loaded query={detail} notFound={t("project.notFound")}>
        {(p) => (
          <>
            <div className="detail-grid">
              <div className="detail-column">
                <section className="card">
                  <h2>{t("project.info")}</h2>
                  <Fields p={p} />
                </section>
              </div>
              <div className="detail-column">
                {/* свёрнута по умолчанию: длинная история не растягивает колонку */}
                <Accordion icon="history" title={t("project.history")} count={p.history.length}>
                  <History events={p.history} />
                </Accordion>
              </div>
            </div>
            <section className="project-orders" aria-labelledby="project-orders-title">
              <h2 id="project-orders-title">
                {t("project.ordersTitle")} <span className="muted">· {p.items.length}</span>
              </h2>
              <DataTable
                label={t("project.ordersTable")}
                rows={p.items}
                rowKey={(a) => a.id}
                rowHref={(a) => assignmentPath(a.id)}
                empty={<EmptyState inline title={t("emptyState.projectOrders.title")} hint={t("emptyState.projectOrders.hint")} />}
                columns={assignmentColumns({
                  detailPath: assignmentPath,
                  who: "assignee",
                  evidence: false,
                  actions: (a) => (
                    <span className="row-actions">
                      <Link
                        className="icon-button"
                        to={assignmentPath(a.id)}
                        title={t("rowAction.open")}
                        aria-label={t("rowAction.label", { action: t("rowAction.open"), number: a.number })}
                      >
                        <Icon name="eye" />
                      </Link>
                    </span>
                  ),
                })}
              />
            </section>
          </>
        )}
      </Loaded>
    </Page>
  );
}

function ProjectActions({ project, onChanged }: { project: ProjectDetail; onChanged: () => void }) {
  const [open, setOpen] = useState(false);
  if (!project.allowed.includes("project_edit")) return null;
  return (
    <>
      <button type="button" className="button button-primary" aria-haspopup="dialog" onClick={() => setOpen(true)}>
        {t("action.edit")}
      </button>
      <Modal open={open} title={t("project.editTitle")} onClose={() => setOpen(false)}>
        <ProjectForm
          project={project}
          onDone={() => {
            setOpen(false);
            onChanged();
          }}
          onCancel={() => setOpen(false)}
        />
      </Modal>
    </>
  );
}

function Fields({ p }: { p: ProjectDetail }) {
  const none = <span className="muted">{t("project.noValue")}</span>;
  return (
    <dl className="fields">
      <dt>{t("project.partner")}</dt>
      <dd>{p.partner}</dd>
      <dt>{t("project.contract")}</dt>
      <dd>{p.contract}</dd>
      <dt>{t("project.contractUntil")}</dt>
      <dd>{p.contractUntil ? formatDate(p.contractUntil) : none}</dd>
      <dt>{t("project.stage")}</dt>
      <dd>{p.stage}</dd>
      <dt>{t("project.head")}</dt>
      <dd>{responsibleOf(p) || none}</dd>
      <dt>{t("project.status")}</dt>
      <dd>
        <ProjectStatusBadge status={p.status} />
      </dd>
      <dt>{t("project.progress")}</dt>
      <dd>
        <ProjectProgress value={p.progress} />
      </dd>
      <dt>{t("project.startOn")}</dt>
      <dd>{p.startOn ? formatDate(p.startOn) : none}</dd>
      <dt>{t("project.endOn")}</dt>
      <dd>{p.endOn ? <DueDate a={{ dueOn: p.endOn, deadline: p.deadline }} layout="inline" /> : none}</dd>
      <dt>{t("project.description")}</dt>
      <dd className="project-description">{p.description || none}</dd>
      <dt>{t("project.lastUpdate")}</dt>
      <dd>{formatDateTime(p.updatedAt)}</dd>
      <dt>{t("project.createdAt")}</dt>
      <dd>{formatDateTime(p.createdAt)}</dd>
    </dl>
  );
}

function History({ events }: { events: ProjectEvent[] }) {
  if (events.length === 0) return <p className="muted">{t("project.historyEmpty")}</p>;
  return (
    <ol className="history">
      {[...events].reverse().map((e) => (
        <li key={e.id}>
          <p className="muted meta">
            {formatDateTime(e.at)} · {e.actor}
          </p>
          {e.action === "project_created" ? (
            <p>{t("project.event.project_created")}</p>
          ) : (
            <>
              <p>{t("project.event.project_updated")}</p>
              {(e.details.changes ?? []).map((c) => (
                <p key={c.field} className="muted">
                  {describeChange(c)}
                </p>
              ))}
            </>
          )}
        </li>
      ))}
    </ol>
  );
}

