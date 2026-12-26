import { useState } from "react";
import { t } from "../i18n";
import { formatDate } from "../shared/format";
import { useApi } from "../shared/api/useApi";
import { Loaded } from "../shared/ui/Loaded";
import { useToast } from "../shared/toast/useToast";
import { DateInput } from "../shared/ui/DateInput";
import { Field } from "../shared/ui/Field";
import { Modal, ModalForm } from "../shared/ui/Modal";
import {
  acceptAssignment,
  approveAssignment,
  archiveAssignment,
  postponeAssignment,
  returnAssignment,
  setAssignmentProject,
  setProgress,
  submitAssignment,
  unarchiveAssignment,
} from "./api";
import type { AssignmentDetail, AssignmentOptions, Command } from "./types";

type Dialog = "progress" | "submit" | "approve" | "return" | "postpone" | "project";
// действия без окна: «Принято» и архив (обратимы, причина не нужна)
type Direct = "accept" | "archive" | "unarchive";

// Кнопки в шапке карточки. Показываются по списку allowed от сервера; это удобство:
// сервер всё равно проверит роль и статус заново и откажет понятным кодом.
// «Принято», «В архив» и «Вернуть из архива» — сразу, без окна; остальные действия — через окно.
export function AssignmentActions({ detail, onChanged }: { detail: AssignmentDetail; onChanged: () => void }) {
  const [dialog, setDialog] = useState<Dialog | null>(null);
  const [busy, setBusy] = useState<Direct | null>(null);
  const toast = useToast();
  const allowed = (c: Command) => detail.allowed.includes(c);
  const close = () => setDialog(null);
  const done = () => {
    setDialog(null);
    onChanged();
  };
  const id = detail.id;

  async function run(kind: Direct, send: (id: number) => Promise<void>, success: string) {
    setBusy(kind);
    try {
      await send(id);
      toast.success(success);
    } catch {
      // текст ошибки тостом показывает слой запросов
    } finally {
      setBusy(null);
      onChanged(); // и после отказа: статус мог измениться у кого-то другого
    }
  }

  const direct = (kind: Direct, label: string, send: (id: number) => Promise<void>, success: string, primary = false) =>
    allowed(kind) && (
      <button
        type="button"
        className={primary ? "button button-primary" : "button"}
        disabled={busy !== null}
        onClick={() => void run(kind, send, success)}
      >
        {busy === kind ? t("action.sending") : label}
      </button>
    );

  const opener = (d: Dialog, label: string, primary = false) =>
    allowed(d) && (
      <button
        type="button"
        className={primary ? "button button-primary" : "button"}
        aria-haspopup="dialog"
        onClick={() => setDialog(d)}
      >
        {label}
      </button>
    );

  const formProps = { onDone: done, onFailed: onChanged, onCancel: close };

  return (
    <>
      {direct("accept", t("action.accept"), acceptAssignment, t("toast.accepted"), true)}
      {opener("progress", t("action.updateProgress"))}
      {opener("submit", t("action.submitForReview"), true)}
      {opener("approve", t("action.approve"), true)}
      {opener("return", t("action.returnForRework"))}
      {opener("postpone", t("action.postpone"))}
      {opener("project", t("action.changeProject"))}
      {direct("archive", t("action.archive"), archiveAssignment, t("toast.archived", { number: detail.number }))}
      {direct("unarchive", t("action.unarchive"), unarchiveAssignment, t("toast.unarchived", { number: detail.number }), true)}

      <Modal open={dialog === "progress"} title={t("action.updateProgress")} onClose={close}>
        <ProgressForm id={id} current={detail.progress} {...formProps} />
      </Modal>
      <Modal open={dialog === "submit"} title={t("action.submitForReview")} onClose={close}>
        <SubmitForm id={id} {...formProps} />
      </Modal>
      <Modal open={dialog === "approve"} title={t("approveConfirm.title")} onClose={close} size="sm">
        <ModalForm
          submitLabel={t("approveConfirm.button")}
          success={t("toast.approved")}
          onSubmit={() => approveAssignment(id)}
          focusCancel
          {...formProps}
        >
          <p>{t("approveConfirm.text")}</p>
        </ModalForm>
      </Modal>
      <Modal open={dialog === "return"} title={t("action.returnForRework")} onClose={close}>
        <ReturnForm id={id} {...formProps} />
      </Modal>
      <Modal open={dialog === "postpone"} title={t("action.postpone")} onClose={close}>
        <PostponeForm id={id} current={detail.dueOn} {...formProps} />
      </Modal>
      <Modal open={dialog === "project"} title={t("action.changeProject")} onClose={close}>
        <ChangeProjectForm detail={detail} {...formProps} />
      </Modal>
    </>
  );
}

interface FormProps {
  id: number;
  onDone: () => void;
  onFailed: () => void;
  onCancel: () => void;
}

function ProgressForm({ id, current, ...rest }: FormProps & { current: number }) {
  const [value, setValue] = useState(String(current));
  return (
    <ModalForm
      submitLabel={t("action.save")}
      success={t("toast.progress", { n: Number(value) })}
      // пустое поле дало бы Number("") === 0 и молча сбросило прогресс; диапазон проверит сервер
      validate={() => (/^\d+$/.test(value.trim()) ? null : { field: "progress", text: t("form.progressInvalid") })}
      onSubmit={() => setProgress(id, Number(value))}
      {...rest}
    >
      <Field name="progress" required label={t("form.progress")}>
        <input type="number" inputMode="numeric" min={0} max={99} step={1} value={value} onChange={(e) => setValue(e.target.value)} />
      </Field>
      <p className="muted hint">{t("form.progressHint")}</p>
    </ModalForm>
  );
}

function SubmitForm({ id, ...rest }: FormProps) {
  const [note, setNote] = useState("");
  const [file, setFile] = useState<File | null>(null);
  return (
    <ModalForm
      submitLabel={t("action.submitForReview")}
      success={t("toast.submitted")}
      onSubmit={() => submitAssignment(id, note, file)}
      {...rest}
    >
      <Field name="note" required label={t("form.note")}>
        <textarea rows={5} value={note} onChange={(e) => setNote(e.target.value)} />
      </Field>
      <p className="muted hint">{t("form.noteHint")}</p>
      <Field name="file" label={t("form.file")}>
        <input
          type="file"
          accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt,.csv,.png,.jpg,.jpeg,.zip"
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
        />
      </Field>
      <p className="muted hint">{t("form.fileHint")}</p>
    </ModalForm>
  );
}

function ReturnForm({ id, ...rest }: FormProps) {
  const [reason, setReason] = useState("");
  return (
    <ModalForm
      submitLabel={t("action.returnForRework")}
      success={t("toast.returned")}
      onSubmit={() => returnAssignment(id, reason)}
      {...rest}
    >
      <Field name="reason" required label={t("form.returnReason")}>
        <textarea rows={4} value={reason} onChange={(e) => setReason(e.target.value)} />
      </Field>
      <p className="muted hint">{t("form.returnHint")}</p>
    </ModalForm>
  );
}

export function PostponeForm({ id, current, ...rest }: FormProps & { current: string }) {
  const [due, setDue] = useState(current);
  const [reason, setReason] = useState("");
  return (
    <ModalForm
      submitLabel={t("action.postpone")}
      success={t("toast.postponed", { date: formatDate(due) })}
      onSubmit={() => postponeAssignment(id, due, reason)}
      {...rest}
    >
      <Field name="due" required label={t("form.postponeDue")}>
        <DateInput value={due} onChange={(e) => setDue(e.target.value)} />
      </Field>
      <Field name="reason" required label={t("form.postponeReason")}>
        <textarea rows={3} value={reason} onChange={(e) => setReason(e.target.value)} />
      </Field>
      <p className="muted hint">{t("form.postponeHint")}</p>
      <p className="muted hint">{t("form.dateHint")}</p>
    </ModalForm>
  );
}

// «Сменить проект»: выбор из проектов или «Без проекта». Список проектов приходит со справочниками формы поручения.
function ChangeProjectForm({ detail, ...rest }: Omit<FormProps, "id"> & { detail: AssignmentDetail }) {
  const options = useApi<AssignmentOptions>("/api/assignments/options");
  if (options.status === "ready") return <ProjectFields detail={detail} projects={options.data.projects} {...rest} />;
  // загрузка списка и ошибка — внутри окна, с теми же отступами, что у тела формы
  return (
    <div className="modal-body">
      <Loaded query={options}>{() => null}</Loaded>
    </div>
  );
}

function ProjectFields({
  detail,
  projects,
  ...rest
}: Omit<FormProps, "id"> & { detail: AssignmentDetail; projects: AssignmentOptions["projects"] }) {
  const [projectId, setProjectId] = useState(detail.projectId ? String(detail.projectId) : "");
  const chosen = projects.find((p) => String(p.id) === projectId);
  return (
    <ModalForm
      submitLabel={t("action.save")}
      success={
        chosen
          ? t("toast.projectSet", { number: detail.number, name: chosen.name })
          : t("toast.projectCleared", { number: detail.number })
      }
      onSubmit={() => setAssignmentProject(detail.id, projectId ? Number(projectId) : null)}
      {...rest}
    >
      <Field name="project" required label={t("form.project")}>
        <select value={projectId} onChange={(e) => setProjectId(e.target.value)}>
          <option value="">{t("form.projectNone")}</option>
          {projects.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </Field>
      <p className="muted hint">{t("form.projectHint")}</p>
    </ModalForm>
  );
}
