import { useState } from "react";
import { t } from "../i18n";
import { formatDate } from "../shared/format";
import { useToast } from "../shared/toast/useToast";
import { Modal, ModalForm } from "../shared/ui/Modal";
import { acceptAssignment, approveAssignment, postponeAssignment, returnAssignment, setProgress, submitAssignment } from "./api";
import type { AssignmentDetail, Command } from "./types";

type Dialog = Exclude<Command, "accept">;

// Кнопки в шапке карточки. Показываются по списку allowed от сервера; это удобство:
// сервер всё равно проверит роль и статус заново и откажет понятным кодом.
// «Принято» — сразу, без окна; остальные действия — через окно.
export function AssignmentActions({ detail, onChanged }: { detail: AssignmentDetail; onChanged: () => void }) {
  const [dialog, setDialog] = useState<Dialog | null>(null);
  const [accepting, setAccepting] = useState(false);
  const toast = useToast();
  const allowed = (c: Command) => detail.allowed.includes(c);
  const close = () => setDialog(null);
  const done = () => {
    setDialog(null);
    onChanged();
  };
  const id = detail.id;

  async function accept() {
    setAccepting(true);
    try {
      await acceptAssignment(id);
      toast.success(t("toast.accepted"));
    } catch {
      // текст ошибки тостом показывает слой запросов
    } finally {
      setAccepting(false);
      onChanged(); // и после отказа: статус мог измениться у кого-то другого
    }
  }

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
      {allowed("accept") && (
        <button type="button" className="button button-primary" disabled={accepting} onClick={accept}>
          {accepting ? t("action.sending") : t("action.accept")}
        </button>
      )}
      {opener("progress", t("action.updateProgress"))}
      {opener("submit", t("action.submitForReview"), true)}
      {opener("approve", t("action.approve"), true)}
      {opener("return", t("action.returnForRework"))}
      {opener("postpone", t("action.postpone"))}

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
      validate={() => (/^\d+$/.test(value.trim()) ? null : t("form.progressInvalid"))}
      onSubmit={() => setProgress(id, Number(value))}
      {...rest}
    >
      <label className="field">
        {t("form.progress")}
        <input type="number" inputMode="numeric" min={0} max={99} step={1} value={value} onChange={(e) => setValue(e.target.value)} />
      </label>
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
      <label className="field">
        {t("form.note")}
        <textarea rows={5} value={note} onChange={(e) => setNote(e.target.value)} aria-required="true" />
      </label>
      <p className="muted hint">{t("form.noteHint")}</p>
      <label className="field">
        {t("form.file")}
        <input
          type="file"
          accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt,.csv,.png,.jpg,.jpeg,.zip"
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
        />
      </label>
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
      <label className="field">
        {t("form.returnReason")}
        <textarea rows={4} value={reason} onChange={(e) => setReason(e.target.value)} aria-required="true" />
      </label>
    </ModalForm>
  );
}

function PostponeForm({ id, current, ...rest }: FormProps & { current: string }) {
  const [due, setDue] = useState(current);
  const [reason, setReason] = useState("");
  return (
    <ModalForm
      submitLabel={t("action.postpone")}
      success={t("toast.postponed", { date: formatDate(due) })}
      onSubmit={() => postponeAssignment(id, due, reason)}
      {...rest}
    >
      <label className="field">
        {t("form.postponeDue")}
        <input type="date" value={due} onChange={(e) => setDue(e.target.value)} aria-required="true" />
      </label>
      <label className="field">
        {t("form.postponeReason")}
        <textarea rows={3} value={reason} onChange={(e) => setReason(e.target.value)} aria-required="true" />
      </label>
      <p className="muted hint">{t("form.postponeHint")}</p>
    </ModalForm>
  );
}
