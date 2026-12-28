import { useState, type InputHTMLAttributes } from "react";
import type { Role } from "../auth/roles";
import { t, tryT } from "../i18n";
import { Field, type FormProblem } from "../shared/ui/Field";
import { Icon } from "../shared/ui/Icon";
import { Modal, ModalForm } from "../shared/ui/Modal";
import { createUser, disableUser, resetUserPassword, updateUser } from "./api";
import { USER_ROLES, type DepartmentName, type UserRow } from "./types";
import "./users.css";

/** Какое окно открыто. Данные пользователя остаются после закрытия, пока окно доигрывает анимацию ухода. */
export interface DialogState {
  open: boolean;
  kind: "create" | "edit" | "password" | "disable";
  user?: UserRow;
}

export const closedDialog: DialogState = { open: false, kind: "create" };

const problem = (field: string, code: string): FormProblem => ({ field, text: tryT(`apiError.${code}`) ?? code });

/** Поле пароля с кнопкой «показать пароль». Свойства от Field (data-field, aria-*) уходят на сам input. */
function PasswordInput(props: InputHTMLAttributes<HTMLInputElement>) {
  const [shown, setShown] = useState(false);
  const label = shown ? t("users.hidePassword") : t("users.showPassword");
  return (
    <span className="password-input">
      <input {...props} type={shown ? "text" : "password"} autoComplete="new-password" maxLength={72} />
      <button type="button" className="icon-button" aria-label={label} title={label} aria-pressed={shown} onClick={() => setShown((v) => !v)}>
        <Icon name={shown ? "eyeOff" : "eye"} />
      </button>
    </span>
  );
}

const LOGIN_PATTERN = /^[A-Za-z0-9_]{3,32}$/;

/** Окна «Новый пользователь», «Изменить», «Сбросить пароль» и подтверждение отключения. Роль и поля проверяет сервер заново. */
export function UserDialogs({
  dialog,
  departments,
  selfId,
  onClose,
  onChanged,
}: {
  dialog: DialogState;
  departments: DepartmentName[];
  selfId: number;
  onClose: () => void;
  onChanged: () => void;
}) {
  const done = () => {
    onClose();
    onChanged();
  };
  const common = { onDone: done, onFailed: onChanged, onCancel: onClose };
  const user = dialog.user;
  return (
    <>
      <Modal open={dialog.open && dialog.kind === "create"} title={t("users.createTitle")} onClose={onClose}>
        <UserForm departments={departments} selfId={selfId} {...common} />
      </Modal>
      <Modal open={dialog.open && dialog.kind === "edit"} title={t("users.editTitle")} onClose={onClose}>
        {user && <UserForm user={user} departments={departments} selfId={selfId} {...common} />}
      </Modal>
      <Modal open={dialog.open && dialog.kind === "password"} title={t("users.resetTitle")} onClose={onClose}>
        {user && <PasswordForm user={user} {...common} />}
      </Modal>
      {/* отключение обратимо, но человек перестаёт входить сразу: окно-подтверждение, фокус на «Отмена» */}
      <Modal open={dialog.open && dialog.kind === "disable"} title={t("users.disableTitle")} onClose={onClose} size="sm">
        {user && (
          <ModalForm
            submitLabel={t("users.disableSubmit")}
            success={t("toast.userDisabled", { name: user.fullName })}
            onSubmit={() => disableUser(user.id)}
            focusCancel
            {...common}
          >
            <p>{t("users.disableText", { name: user.fullName })}</p>
          </ModalForm>
        )}
      </Modal>
    </>
  );
}

interface FormProps {
  onDone: () => void;
  onFailed: () => void;
  onCancel: () => void;
}

// user не задан — создание, задан — правка (логин и пароль в ней не меняются).
function UserForm({
  user,
  departments,
  selfId,
  ...form
}: { user?: UserRow; departments: DepartmentName[]; selfId: number } & FormProps) {
  const [fullName, setFullName] = useState(user?.fullName ?? "");
  const [login, setLogin] = useState(user?.login ?? "");
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");
  const [role, setRole] = useState<Role | "">(user?.role ?? "");
  const [departmentId, setDepartmentId] = useState(user?.departmentId ? String(user.departmentId) : "");
  const isHead = role === "executor";
  const self = user?.id === selfId;

  function chooseRole(next: Role | "") {
    setRole(next);
    if (next !== "executor") setDepartmentId(""); // отдел бывает только у начальника отдела
  }

  // Проверка до запроса; те же правила повторяет сервер и отвечает кодом.
  function validate(): FormProblem | null {
    if (!fullName.trim()) return problem("fullName", "user_name_required");
    if (!user) {
      if (!login.trim()) return problem("login", "user_login_required");
      if (!LOGIN_PATTERN.test(login.trim())) return problem("login", "user_login_invalid");
      if ([...password].length < 8) return problem("password", "user_password_too_short");
      if (password !== repeat) return { field: "passwordRepeat", text: t("users.passwordMismatch") };
    }
    if (!role) return problem("role", "user_role_invalid");
    if (isHead && !departmentId) return problem("department", "user_department_required");
    return null;
  }

  const dept = isHead ? Number(departmentId) : 0;
  return (
    <ModalForm
      submitLabel={user ? t("action.save") : t("users.createSubmit")}
      success={user ? t("toast.userUpdated", { name: fullName.trim() }) : t("toast.userCreated", { name: fullName.trim() })}
      validate={validate}
      onSubmit={() =>
        user
          ? updateUser(user.id, { fullName, role: role as Role, departmentId: dept })
          : createUser({ fullName, login, password, role: role as Role, departmentId: dept })
      }
      {...form}
    >
      <Field name="fullName" required label={t("users.fullName")}>
        <input value={fullName} onChange={(e) => setFullName(e.target.value)} maxLength={100} autoComplete="off" autoFocus />
      </Field>
      <Field name="login" required label={t("users.login")}>
        <input
          value={login}
          onChange={(e) => setLogin(e.target.value)}
          maxLength={32}
          autoComplete="off"
          autoCapitalize="none"
          spellCheck={false}
          disabled={Boolean(user)}
        />
      </Field>
      <p className="muted hint">{user ? t("users.loginFixed") : t("users.loginHint")}</p>
      {!user && (
        <>
          <Field name="password" required label={t("users.password")}>
            <PasswordInput value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
          <p className="muted hint">{t("users.passwordHint")}</p>
          <Field name="passwordRepeat" required label={t("users.passwordRepeat")}>
            <PasswordInput value={repeat} onChange={(e) => setRepeat(e.target.value)} />
          </Field>
        </>
      )}
      <Field name="role" required label={t("users.role")}>
        <select value={role} onChange={(e) => chooseRole(e.target.value as Role | "")} disabled={self}>
          <option value="">{t("users.chooseRole")}</option>
          {USER_ROLES.map((r) => (
            <option key={r} value={r}>
              {t(`users.roleName.${r}`)}
            </option>
          ))}
        </select>
      </Field>
      {self && <p className="muted hint">{t("users.selfRoleHint")}</p>}
      {/* отдел обязателен только у начальника отдела (звёздочка), у остальных поле недоступно */}
      <Field name="department" required={isHead} label={t("users.department")}>
        <select value={departmentId} onChange={(e) => setDepartmentId(e.target.value)} disabled={!isHead}>
          <option value="">{t("users.chooseDepartment")}</option>
          {departments.map((d) => (
            <option key={d.id} value={d.id}>
              {d.name}
            </option>
          ))}
        </select>
      </Field>
      <p className="muted hint">{t("users.departmentHint")}</p>
    </ModalForm>
  );
}

function PasswordForm({ user, ...form }: { user: UserRow } & FormProps) {
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");

  function validate(): FormProblem | null {
    if ([...password].length < 8) return problem("password", "user_password_too_short");
    if (password !== repeat) return { field: "passwordRepeat", text: t("users.passwordMismatch") };
    return null;
  }

  return (
    <ModalForm
      submitLabel={t("users.resetSubmit")}
      success={t("toast.passwordReset", { name: user.fullName })}
      validate={validate}
      onSubmit={() => resetUserPassword(user.id, password)}
      {...form}
    >
      <p className="muted hint">{t("users.resetText", { name: user.fullName })}</p>
      <Field name="password" required label={t("users.password")}>
        <PasswordInput value={password} onChange={(e) => setPassword(e.target.value)} autoFocus />
      </Field>
      <p className="muted hint">{t("users.passwordHint")}</p>
      <Field name="passwordRepeat" required label={t("users.passwordRepeat")}>
        <PasswordInput value={repeat} onChange={(e) => setRepeat(e.target.value)} />
      </Field>
    </ModalForm>
  );
}
