import { t } from "../i18n";
import { Icon } from "../shared/ui/Icon";
import type { UserRow } from "./types";
import "./users.css";

/** Иконки действий над учётной записью в строке таблицы; набор — из allowed от сервера. */
export function UserRowActions({
  user,
  onEdit,
  onPassword,
  onDisable,
  onEnable,
}: {
  user: UserRow;
  onEdit: () => void;
  onPassword: () => void;
  onDisable: () => void;
  onEnable: () => void;
}) {
  const label = (action: string) => t("rowAction.label", { action, number: user.fullName });
  const allowed = (c: UserRow["allowed"][number]) => user.allowed.includes(c);
  return (
    <span className="row-actions">
      {allowed("user_edit") && (
        <button type="button" className="icon-button" title={t("rowAction.edit")} aria-label={label(t("rowAction.edit"))} aria-haspopup="dialog" onClick={onEdit}>
          <Icon name="edit" />
        </button>
      )}
      {allowed("user_reset_password") && (
        <button
          type="button"
          className="icon-button"
          title={t("rowAction.resetPassword")}
          aria-label={label(t("rowAction.resetPassword"))}
          aria-haspopup="dialog"
          onClick={onPassword}
        >
          <Icon name="key" />
        </button>
      )}
      {allowed("user_disable") && (
        <button type="button" className="icon-button" title={t("rowAction.disable")} aria-label={label(t("rowAction.disable"))} aria-haspopup="dialog" onClick={onDisable}>
          <Icon name="pause" />
        </button>
      )}
      {allowed("user_enable") && (
        <button type="button" className="icon-button" title={t("rowAction.enable")} aria-label={label(t("rowAction.enable"))} onClick={onEnable}>
          <Icon name="play" />
        </button>
      )}
    </span>
  );
}
