export interface Health {
  status: "ok" | "degraded";
  db: "ok" | "error";
  migration: string;
}

// Сервер отвечает 503 с тем же JSON, когда БД недоступна, поэтому тело читаем при любом коде.
export async function fetchHealth(signal?: AbortSignal): Promise<Health> {
  const res = await fetch("/api/healthz", { signal, cache: "no-store" });
  return (await res.json()) as Health;
}
