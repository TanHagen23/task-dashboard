export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
  ) {
    super(`${status} ${code}`);
  }
}

// AuthProvider подписывается, чтобы истёкшая сессия сразу вела на страницу входа.
let onUnauthenticated: () => void = () => {};

export function setUnauthenticatedHandler(handler: () => void): void {
  onUnauthenticated = handler;
}

interface RequestOptions {
  method?: "GET" | "POST";
  body?: unknown;
  signal?: AbortSignal;
}

// Cookie с сессией httpOnly: браузер прикладывает её сам, из JS она не читается.
export async function api<T>(path: string, { method = "GET", body, signal }: RequestOptions = {}): Promise<T> {
  const res = await fetch(path, {
    method,
    signal,
    cache: "no-store",
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    const data = (await res.json().catch(() => null)) as { error?: string } | null;
    const error = new ApiError(res.status, data?.error ?? "unknown");
    if (error.code === "unauthenticated") onUnauthenticated();
    throw error;
  }
  return (res.status === 204 ? undefined : await res.json()) as T;
}
