import { useState } from "react";
import { t } from "../i18n";
import { useToast } from "../shared/toast/useToast";
import { enableUser } from "./api";
import { closedDialog, type DialogState } from "./UserDialogs";
import type { UserRow } from "./types";

/** Состояние окон и включение без окна («Включить» — одна кнопка). Ошибку сервера показывает сам api(), здесь только перечитывание. */
export function useUserActions(onChanged: () => void) {
  const [dialog, setDialog] = useState<DialogState>(closedDialog);
  const toast = useToast();
  return {
    dialog,
    open: (kind: DialogState["kind"], user?: UserRow) => setDialog({ open: true, kind, user }),
    close: () => setDialog((d) => ({ ...d, open: false })),
    enable: async (user: UserRow) => {
      try {
        await enableUser(user.id);
      } catch {
        onChanged(); // например, уже включил другой администратор: на экране актуальное
        return;
      }
      toast.success(t("toast.userEnabled", { name: user.fullName }));
      onChanged();
    },
  };
}
