import { useState } from "react";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Loaded } from "../shared/ui/Loaded";
import { DateInput } from "../shared/ui/DateInput";
import { Field } from "../shared/ui/Field";
import { ModalForm } from "../shared/ui/Modal";
import { createAssignment } from "./api";
import type { AssignmentOptions } from "./types";

// Форма помощника в окне на странице «Поручения». Номер, статус «Новое» и прогресс 0 ставит сервер.
export function NewAssignmentForm({ onDone, onCancel }: { onDone: () => void; onCancel: () => void }) {
  const options = useApi<AssignmentOptions>("/api/assignments/options");
  if (options.status === "ready") return <Fields options={options.data} onDone={onDone} onCancel={onCancel} />;
  // загрузка списков и ошибка — с теми же полями, что и тело формы
  return (
    <div className="modal-body">
      <Loaded query={options}>{() => null}</Loaded>
    </div>
  );
}

function Fields({ options, onDone, onCancel }: { options: AssignmentOptions; onDone: () => void; onCancel: () => void }) {
  const [title, setTitle] = useState("");
  const [assigneeId, setAssigneeId] = useState("");
  // Начальник Службы один: подставляем его, если выбор из одного. Заполненное само поле без звёздочки (сервер его всё равно требует)
  const givenByDefault = options.chiefs.length === 1;
  const [givenById, setGivenById] = useState(givenByDefault ? String(options.chiefs[0].id) : "");
  const [dueOn, setDueOn] = useState("");
  const [projectId, setProjectId] = useState(""); // необязательно

  return (
    <ModalForm
      submitLabel={t("action.create")}
      success={(created: { number: string }) => t("toast.created", { number: created.number })}
      onSubmit={() =>
        createAssignment({
          title,
          assigneeId: Number(assigneeId),
          givenById: Number(givenById),
          dueOn,
          projectId: projectId ? Number(projectId) : null,
        })
      }
      onDone={onDone}
      onCancel={onCancel}
    >
      <p className="muted hint">{t("newAssignment.subtitle")}</p>
      <Field name="title" required label={t("newAssignment.text")}>
        {/* autoFocus: поля появляются после загрузки списков, когда окно уже открыто */}
        <textarea rows={4} value={title} onChange={(e) => setTitle(e.target.value)} autoFocus />
      </Field>
      <Field name="assignee" required label={t("newAssignment.assignee")}>
        <select value={assigneeId} onChange={(e) => setAssigneeId(e.target.value)}>
          <option value="">{t("newAssignment.choose")}</option>
          {options.executors.map((p) => (
            <option key={p.id} value={p.id}>
              {p.department ? `${p.fullName} — ${p.department}` : p.fullName}
            </option>
          ))}
        </select>
      </Field>
      <p className="muted hint">{t("newAssignment.assigneeHint")}</p>
      <Field name="givenBy" required={!givenByDefault} label={t("newAssignment.givenBy")}>
        <select value={givenById} onChange={(e) => setGivenById(e.target.value)}>
          <option value="">{t("newAssignment.choose")}</option>
          {options.chiefs.map((p) => (
            <option key={p.id} value={p.id}>
              {p.fullName}
            </option>
          ))}
        </select>
      </Field>
      <Field name="due" required label={t("newAssignment.due")}>
        <DateInput min={options.today} value={dueOn} onChange={(e) => setDueOn(e.target.value)} />
      </Field>
      <p className="muted hint">{t("form.dateHint")}</p>
      {/* проектов может не быть вовсе: тогда поля нет */}
      {options.projects.length > 0 && (
        <Field name="project" label={t("newAssignment.project")}>
          <select value={projectId} onChange={(e) => setProjectId(e.target.value)}>
            <option value="">{t("newAssignment.noProject")}</option>
            {options.projects.map((p) => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </select>
        </Field>
      )}
    </ModalForm>
  );
}
