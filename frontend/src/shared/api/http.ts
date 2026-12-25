export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
  ) {
    super(`${status} ${code}`);
  }
}

/** Запрос не дошёл до Go-сервера: нет сети, сервер выключен или прокси не достучался. */
export class NetworkError extends Error {
  constructor() {
    super("server unreachable");
  }
}

// AuthProvider подписывается, чтобы истёкшая сессия сразу вела на страницу входа.
let onUnauthenticated: () => void = () => {};

export function setUnauthenticatedHandler(handler: () => void): void {
  onUnauthenticated = handler;
}

/** После успешного изменяющего запроса (POST) на window приходит это событие: колокольчик обновляется сразу. */
export const MUTATION_EVENT = "td:mutated";

// Уведомления о запросах для тостов (shared/toast): связь пропала, связь есть, сервер отказал.
export type ApiNotice = { type: "offline" } | { type: "online" } | { type: "error"; error: ApiError };

let notify: (notice: ApiNotice) => void = () => {};

export function setApiNoticeHandler(handler: (notice: ApiNotice) => void): void {
  notify = handler;
}

interface RequestOptions {
  method?: "GET" | "POST" | "PUT";
  body?: unknown; // объект уходит как JSON, FormData (сдача с файлом) как есть
  signal?: AbortSignal;
  /** Отказ сервера покажет сам вызывающий (фоновое обновление дашборда). Обрыв связи сообщается всегда. */
  quiet?: boolean;
}

// Cookie с сессией httpOnly: браузер прикладывает её сам, из JS она не читается.
export async function api<T>(path: string, { method = "GET", body, signal, quiet = false }: RequestOptions = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      signal,
      cache: "no-store",
      // у FormData заголовок с границей частей браузер ставит сам
      headers: body === undefined || body instanceof FormData ? undefined : { "Content-Type": "application/json" },
      body: body === undefined || body instanceof FormData ? (body as FormData | undefined) : JSON.stringify(body),
    });
  } catch (err) {
    if (signal?.aborted) throw err; // отменили сами: не сбой
    notify({ type: "offline" });
    throw new NetworkError();
  }
  if (!res.ok) {
    const data = (await res.json().catch(() => null)) as { error?: string } | null;
    // Наш сервер всегда отвечает JSON с кодом. 5xx без него — ответ прокси или шлюза, до сервера не дошли.
    if (!data?.error && res.status >= 500) {
      notify({ type: "offline" });
      throw new NetworkError();
    }
    notify({ type: "online" });
    const error = new ApiError(res.status, data?.error ?? "unknown");
    // нет сессии — штатный случай (первый заход, истёкший вход): AuthProvider ведёт на вход без тоста
    if (error.code === "unauthenticated") onUnauthenticated();
    else if (!quiet) notify({ type: "error", error });
    throw error;
  }
  notify({ type: "online" });
  // вход и выход данных поручений не меняют; после выхода колокольчик получил бы 401
  if (method !== "GET" && !path.startsWith("/api/auth/")) window.dispatchEvent(new Event(MUTATION_EVENT));
  return (res.status === 204 ? undefined : await res.json()) as T;
}
