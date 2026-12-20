import { t, tryT } from "../../i18n";
import { ApiError } from "./http";

// Понятный текст ошибки действия: по коду из ответа сервера, а не «Error 409».
export function errorText(err: unknown): string {
  if (err instanceof ApiError) return tryT(`apiError.${err.code}`) ?? t("apiError.unknown");
  return t("common.serverUnavailable"); // fetch не дошёл до сервера
}
