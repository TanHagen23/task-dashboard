import { useState } from "react";
import { tryT, t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Loaded } from "../shared/ui/Loaded";
import { ModalForm } from "../shared/ui/Modal";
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

const problem = (code: string) => tryT(`apiError.${code}`) ?? code;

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
  const [stage, setStage] = useState(project?.stage ?? "");
  const [departmentId, setDepartmentId] = useState(project?.departmentId ? String(project.departmentId) : "");
  const [status, setStatus] = useState<ProjectStatus>(project?.status ?? "on_track");
  const [progress, setProgress] = useState(String(project?.progress ?? 0));
  const [startOn, setStartOn] = useState(project?.startOn ?? "");
  const [endOn, setEndOn] = useState(project?.endOn ?? "");
  const [description, setDescription] = useState(project?.description ?? "");

  // Проверка до запроса; те же правила повторяет сервер и отвечает кодом.
  function validate(): string | null {
    if (!name.trim()) return problem("project_name_required");
    if (!partner.trim()) return problem("project_partner_required");
    if (!contract.trim()) return problem("project_contract_required");
    if (!stage.trim()) return problem("project_stage_required");
    if (!departmentId) return problem("project_department_invalid");
    // пустое поле дало бы Number("") === 0 и молча сбросило процент
    if (!/^\d+$/.test(progress.trim()) || Number(progress) > 100) return problem("project_progress_invalid");
    if (!startOn || !endOn) return t("apiError.bad_date");
    if (endOn < startOn) return problem("project_dates_order");
    return null;
  }

  const body = () => ({
    name,
    partner,
    contract,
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
      <label className="field">
        {t("project.name")}
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={t("project.namePlaceholder")}
          maxLength={150}
          aria-required="true"
          autoFocus
        />
      </label>
      <label className="field">
        {t("project.partner")}
        <input value={partner} onChange={(e) => setPartner(e.target.value)} maxLength={150} aria-required="true" />
      </label>
      <div className="form-row">
        <label className="field">
          {t("project.contract")}
          <input value={contract} onChange={(e) => setContract(e.target.value)} maxLength={50} aria-required="true" />
        </label>
        <label className="field">
          {t("project.stage")}
          <input value={stage} onChange={(e) => setStage(e.target.value)} maxLength={100} aria-required="true" />
        </label>
      </div>
      <label className="field">
        {t("project.department")}
        <select value={departmentId} onChange={(e) => setDepartmentId(e.target.value)} aria-required="true">
          <option value="">{t("project.chooseDepartment")}</option>
          {departments.map((d) => (
            <option key={d.id} value={d.id}>
              {d.name}
            </option>
          ))}
        </select>
      </label>
      <div className="form-row">
        <label className="field">
          {t("project.status")}
          <select value={status} onChange={(e) => setStatus(e.target.value as ProjectStatus)}>
            {PROJECT_STATUSES.map((s) => (
              <option key={s} value={s}>
                {t(`projectStatus.${s}`)}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          {t("project.progress")}, %
          <input
            type="number"
            inputMode="numeric"
            min={0}
            max={100}
            step={1}
            value={progress}
            onChange={(e) => setProgress(e.target.value)}
            aria-required="true"
          />
        </label>
      </div>
      <p className="muted hint">{t("project.progressHint")}</p>
      <div className="form-row">
        <label className="field">
          {t("project.startOn")}
          <input type="date" value={startOn} max={endOn || undefined} onChange={(e) => setStartOn(e.target.value)} aria-required="true" />
        </label>
        <label className="field">
          {t("project.endOn")}
          <input type="date" value={endOn} min={startOn || undefined} onChange={(e) => setEndOn(e.target.value)} aria-required="true" />
        </label>
      </div>
      <label className="field">
        {t("project.description")}
        <textarea rows={3} value={description} onChange={(e) => setDescription(e.target.value)} maxLength={1000} />
      </label>
      <p className="muted hint">{t("project.descriptionHint")}</p>
    </ModalForm>
  );
}
