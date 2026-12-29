import { Link, useParams } from "react-router";
import { useUser } from "../auth/AuthContext";
import { homePath } from "../auth/roles";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { formatDate, formatDateTime } from "../shared/format";
import { Accordion } from "../shared/ui/Accordion";
import { Count } from "../shared/ui/Count";
import { Icon } from "../shared/ui/Icon";
import { Loaded } from "../shared/ui/Loaded";
import { Page } from "../shared/layout/Page";
import { AssignmentActions } from "./AssignmentActions";
import { fileUrl } from "./api";
import { deadlineNote } from "./AssignmentTable";
import { DueDate } from "./DueDate";
import { StatusBadge } from "./StatusBadge";
import type { AssignmentDetail, HistoryEvent, Submission } from "./types";
import "./assignments.css";

// Одна карточка для всех ролей: набор кнопок определяет сервер (allowed).
export function AssignmentDetailPage() {
  const { id } = useParams();
  const { role } = useUser();
  const detail = useApi<AssignmentDetail>(`/api/assignments/${Number(id)}`, { live: true });
  // заголовок появляется вместе с данными; ссылка «назад» есть и при загрузке, и при ошибке
  const loaded = detail.status === "ready" ? detail.data : null;
  // из архивной карточки «назад» ведёт во вкладку «Архив» (её видят начальник и помощник)
  const back = loaded?.archivedAt && role !== "executor" ? "/assignments?tab=archive" : homePath(role);

  return (
    <Page
      width="medium"
      back={{ to: back, label: t("detail.back") }}
      title={loaded?.title}
      tabTitle={loaded?.number}
      subtitle={loaded?.number}
      actions={loaded && <AssignmentActions detail={loaded} onChanged={detail.reload} />}
    >
      <Loaded query={detail} notFound={t("detail.notFound")}>
        {(d) => (
          // Две независимые колонки: слева «Поручение», справа доказательство и история.
          // Высота каждой карточки — по содержимому. На узком экране колонки встают друг под друга.
          // Действия — кнопками в шапке страницы (AssignmentActions), формы — в окнах.
          <>
            {d.archivedAt && (
              <p className="archived-note" role="note">
                <Icon name="archive" />
                <span>
                  <strong>{t("detail.archived")}</strong>{" "}
                  {t("detail.archivedSince", { date: formatDateTime(d.archivedAt), name: d.archivedBy ?? "" })}.{" "}
                  <span className="muted">{t("detail.archivedNote")}</span>
                </span>
              </p>
            )}
            <div className="detail-grid">
              <div className="detail-column">
                <section className="card">
                  <h2>{t("detail.info")}</h2>
                  <Fields d={d} />
                </section>
              </div>
              <div className="detail-column">
                {d.submissions.length === 0 ? (
                  <section className="card card-placeholder">
                    <h2>{t("detail.evidence")}</h2>
                    <p className="muted">{t(role === "executor" ? "detail.evidenceEmptyOwn" : "detail.evidenceEmpty")}</p>
                  </section>
                ) : (
                  <section className="card">
                    <h2>{t("detail.evidence")}</h2>
                    <Evidence assignmentId={d.id} submissions={d.submissions} />
                  </section>
                )}
                {/* свёрнута по умолчанию: длинная история не растягивает колонку */}
                <Accordion icon="history" title={t("detail.history")} count={d.history.length}>
                  <History events={d.history} />
                </Accordion>
              </div>
            </div>
          </>
        )}
      </Loaded>
    </Page>
  );
}

function Fields({ d }: { d: AssignmentDetail }) {
  const { role } = useUser();
  const note = deadlineNote(d);
  return (
    <dl className="fields">
      {/* номер уже в заголовке страницы, в полях его не повторяем */}
      {d.project && (
        <>
          <dt>{t("assignment.project")}</dt>
          <dd>
            {role === "executor" || !d.projectId ? (
              d.project
            ) : (
              <Link to={`/projects/${d.projectId}`}>{d.project}</Link>
            )}
          </dd>
        </>
      )}
      <dt>{t("assignment.givenBy")}</dt>
      <dd>{d.givenBy}</dd>
      <dt>{t("detail.createdBy")}</dt>
      <dd>{d.createdBy}</dd>
      <dt>{t("assignment.assignee")}</dt>
      <dd>
        {d.assignee}
        <small className="muted"> · {d.department}</small>
      </dd>
      <dt>{t("assignment.givenOn")}</dt>
      <dd>{formatDate(d.givenOn)}</dd>
      <dt>{t("assignment.due")}</dt>
      <dd>
        <DueDate a={d} layout="inline" note={note} />
      </dd>
      <dt>{t("assignment.status")}</dt>
      <dd>
        <StatusBadge assignment={d} />
      </dd>
      <dt>{t("assignment.progress")}</dt>
      <dd>
        <div className="progress">
          <progress max={100} value={d.progress} aria-label={t("assignment.progress")} role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={d.progress} />
          <span>
            <Count value={d.progress} />%
          </span>
        </div>
      </dd>
      {d.acceptedAt && (
        <>
          <dt>{t("detail.acceptedAt")}</dt>
          <dd>{formatDateTime(d.acceptedAt)}</dd>
        </>
      )}
      {d.submittedAt && (
        <>
          <dt>{t("detail.submittedAt")}</dt>
          <dd>{formatDateTime(d.submittedAt)}</dd>
        </>
      )}
      {d.completedAt && (
        <>
          <dt>{t("detail.completedAt")}</dt>
          <dd>{formatDateTime(d.completedAt)}</dd>
        </>
      )}
    </dl>
  );
}

function formatSize(bytes: number): string {
  if (bytes >= 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1).replace(".", ",")} ${t("units.mb")}`;
  if (bytes >= 1024) return `${Math.round(bytes / 1024)} ${t("units.kb")}`;
  return `${bytes} ${t("units.bytes")}`;
}

function Evidence({ assignmentId, submissions }: { assignmentId: number; submissions: Submission[] }) {
  const newestFirst = [...submissions].reverse();
  return (
    <ol className="evidence-list">
      {newestFirst.map((s, i) => (
        <li key={s.id}>
          <p className="muted meta">
            {submissions.length > 1 && <>{t("detail.evidenceNumber", { n: submissions.length - i })} · </>}
            {formatDateTime(s.createdAt)} · {s.submittedBy}
          </p>
          <p className="note">{s.note}</p>
          {s.fileName && (
            <p>
              <span className="muted">{t("detail.file")}: </span>
              <a href={fileUrl(assignmentId, s.id)} download>
                {s.fileName}
              </a>
              {s.fileSize ? <span className="muted"> ({formatSize(s.fileSize)})</span> : null}
            </p>
          )}
        </li>
      ))}
    </ol>
  );
}

function eventText(e: HistoryEvent): { text: string; reason?: string; file?: string } {
  const d = e.details;
  const text = (key: Parameters<typeof t>[0], vars?: Record<string, string | number>) => t(key, vars);
  switch (e.action) {
    case "order_created":
      return {
        text:
          typeof d.project === "string" && d.project
            ? text("event.order_createdInProject", { project: d.project })
            : text("event.order_created"),
      };
    case "order_project_changed": {
      const name = (v: unknown) => (typeof v === "string" && v ? v : text("event.order_noProject"));
      return { text: text("event.order_project_changed", { from: name(d.from), to: name(d.to) }) };
    }
    case "order_accepted":
      return { text: d.implicit ? text("event.order_acceptedImplicit") : text("event.order_accepted") };
    case "order_progress_changed":
      return { text: text("event.order_progress_changed", { from: String(d.from), to: String(d.to) }) };
    case "order_submitted":
      return { text: text("event.order_submitted"), file: typeof d.file === "string" ? d.file : undefined };
    case "order_approved":
      return { text: text("event.order_approved") };
    case "order_returned":
      return { text: text("event.order_returned"), reason: String(d.reason ?? "") };
    case "order_archived":
      return { text: text("event.order_archived") };
    case "order_unarchived":
      return { text: text("event.order_unarchived") };
    case "order_deadline_changed":
      return {
        text: text("event.order_deadline_changed", { from: formatDate(String(d.from)), to: formatDate(String(d.to)) }),
        reason: String(d.reason ?? ""),
      };
  }
  return { text: e.action };
}

function History({ events }: { events: HistoryEvent[] }) {
  if (events.length === 0) return <p className="muted">{t("detail.historyEmpty")}</p>;
  return (
    <ol className="history">
      {[...events].reverse().map((e) => {
        const { text, reason, file } = eventText(e);
        return (
          <li key={e.id}>
            <p className="muted meta">
              {formatDateTime(e.at)} · {e.actor}
            </p>
            <p>{text}</p>
            {file && (
              <p className="muted">
                {t("detail.file")}: {file}
              </p>
            )}
            {reason && (
              <p className="muted">
                {t("detail.reason")}: {reason}
              </p>
            )}
          </li>
        );
      })}
    </ol>
  );
}
