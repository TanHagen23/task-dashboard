import { useState } from "react";
import { tryT, t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Loaded } from "../shared/ui/Loaded";
import { DateInput } from "../shared/ui/DateInput";
import { Field } from "../shared/ui/Field";
import { ModalForm } from "../shared/ui/Modal";
import type { FormProblem } from "../shared/ui/Field";
import { createProject, updateProject } from "./api";
import { PROJECT_STATUSES, type Project, type ProjectStatus } from "./types";
import "./projects.css";

interface Department {
  id: number;
  name: string;
}

// Окно «Новый проект» и «Изменить проект» (только помощник; сервер проверяет роль и поля заново).
// project не задан — создание, задан — правка того же набора полей.
export function ProjectForm({
  project,
  onDone,
  onCancel,
}: {
  project?: Project;
  onDone: () => void;
  onCancel: () => void;
}) {
  const departments = useApi<{ items: Department[] }>("/api/departments");
  if (departments.status === "ready") {
    return <Fields project={project} departments={departments.data.items} onDone={onDone} onCancel={onCancel} />;
  }
  // загрузка отделов и ошибка — внутри окна, с теми же отступами, что у тела формы
  return (
    <div className="modal-body">
      <Loaded query={departments}>{() => null}</Loaded>
    </div>
  );
}

const problem = (field: string, code: string): FormProblem => ({ field, text: tryT(`apiError.${code}`) ?? code });

function Fields({
  project,
  departments,
  onDone,
  onCancel,
}: {
  project?: Project;
  departments: Department[];
  onDone: () => void;
  onCancel: () => void;
}) {
  const [name, setName] = useState(project?.name ?? "");
  const [partner, setPartner] = useState(project?.partner ?? "");
  const [contract, setContract] = useState(project?.contract ?? "");
  const [contractUntil, setContractUntil] = useState(project?.contractUntil ?? "");
  const [stage, setStage] = useState(project?.stage ?? "");
  const [departmentId, setDepartmentId] = useState(project?.departmentId ? String(project.departmentId) : "");
  const [status, setStatus] = useState<ProjectStatus>(project?.status ?? "on_track");
  const [progress, setProgress] = useState(String(project?.progress ?? 0));
  const [startOn, setStartOn] = useState(project?.startOn ?? "");
  const [endOn, setEndOn] = useState(project?.endOn ?? "");
  const [description, setDescription] = useState(project?.description ?? "");

  // Проверка до запроса; те же правила повторяет сервер и отвечает кодом.
  function validate(): FormProblem | null {
    if (!name.trim()) return problem("name", "project_name_required");
    if (!partner.trim()) return problem("partner", "project_partner_required");
    if (!contract.trim()) return problem("contract", "project_contract_required");
    if (!stage.trim()) return problem("stage", "project_stage_required");
    if (!departmentId) return problem("department", "project_department_invalid");
    // пустое поле дало бы Number("") === 0 и молча сбросило процент
    if (!/^\d+$/.test(progress.trim()) || Number(progress) > 100) return problem("progress", "project_progress_invalid");
    if (!startOn) return problem("startOn", "bad_date");
    if (!endOn) return problem("endOn", "bad_date");
    if (endOn < startOn) return problem("endOn", "project_dates_order");
    return null;
  }

  const body = () => ({
    name,
    partner,
    contract,
    contractUntil,
    stage,
    departmentId: Number(departmentId),
    status,
    progress: Number(progress),
    startOn,
    endOn,
    description,
  });

  const legacy = project && (!project.departmentId || !project.startOn || !project.endOn);

  return (
    <ModalForm
      submitLabel={project ? t("action.save") : t("project.createSubmit")}
      success={project ? t("toast.projectUpdated", { name: name.trim() }) : t("toast.projectCreated", { name: name.trim() })}
      validate={validate}
      onSubmit={() => (project ? updateProject(project.id, body()) : createProject(body()))}
      onDone={onDone}
      onCancel={onCancel}
    >
      {legacy && <p className="muted hint">{t("project.legacyHint")}</p>}
      <Field name="name" required label={t("project.name")}>
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={t("project.namePlaceholder")}
          maxLength={150}
         
          autoFocus
        />
      </Field>
      <Field name="partner" required label={t("project.partner")}>
        <input value={partner} onChange={(e) => setPartner(e.target.value)} maxLength={150} />
      </Field>
      <div className="form-row">
        <Field name="contract" required label={t("project.contract")}>
          <input value={contract} onChange={(e) => setContract(e.target.value)} maxLength={50} />
        </Field>
        <Field name="contractUntil" label={t("project.contractUntil")}>
          <DateInput value={contractUntil} onChange={(e) => setContractUntil(e.target.value)} />
        </Field>
      </div>
      <Field name="stage" required label={t("project.stage")}>
        <input value={stage} onChange={(e) => setStage(e.target.value)} maxLength={100} />
      </Field>
      <Field name="department" required label={t("project.department")}>
        <select value={departmentId} onChange={(e) => setDepartmentId(e.target.value)}>
          <option value="">{t("project.chooseDepartment")}</option>
          {departments.map((d) => (
            <option key={d.id} value={d.id}>
              {d.name}
            </option>
          ))}
        </select>
      </Field>
      <div className="form-row">
        {/* у нового проекта статус и исполнение подставлены (По плану, 0): звёздочки нет; при правке значение берётся из записи и вводится человеком */}
        <Field name="status" required={Boolean(project)} label={t("project.status")}>
          <select value={status} onChange={(e) => setStatus(e.target.value as ProjectStatus)}>
            {PROJECT_STATUSES.map((s) => (
              <option key={s} value={s}>
                {t(`projectStatus.${s}`)}
              </option>
            ))}
          </select>
        </Field>
        <Field name="progress" required={Boolean(project)} label={`${t("project.progress")}, %`}>
          <input
            type="number"
            inputMode="numeric"
            min={0}
            max={100}
            step={1}
            value={progress}
            onChange={(e) => setProgress(e.target.value)}
           
          />
        </Field>
      </div>
      <p className="muted hint">{t("project.progressHint")}</p>
      <div className="form-row">
        <Field name="startOn" required label={t("project.startOn")}>
          <DateInput value={startOn} max={endOn || undefined} onChange={(e) => setStartOn(e.target.value)} />
        </Field>
        <Field name="endOn" required label={t("project.endOn")}>
          <DateInput value={endOn} min={startOn || undefined} onChange={(e) => setEndOn(e.target.value)} />
        </Field>
      </div>
      <p className="muted hint">{t("form.dateHint")}</p>
      <Field name="description" label={t("project.description")}>
        <textarea rows={3} value={description} onChange={(e) => setDescription(e.target.value)} maxLength={1000} />
      </Field>
      <p className="muted hint">{t("project.descriptionHint")}</p>
    </ModalForm>
  );
}
