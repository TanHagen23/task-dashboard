// "2026-12-20" → "20.12.2026". Без Date, чтобы часовой пояс браузера не сдвигал день.
export function formatDate(iso: string): string {
  return iso.split("-").reverse().join(".");
}

// "17–23.12" или "31.12–06.01".
export function formatDateRange(from: string, to: string): string {
  const [, fromMonth, fromDay] = from.split("-");
  const [, toMonth, toDay] = to.split("-");
  const start = fromMonth === toMonth ? fromDay : `${fromDay}.${fromMonth}`;
  return `${start}–${toDay}.${toMonth}`;
}

// "2026-12-17T14:05:09+05:00" → "14:05": время Службы, а не часового пояса браузера.
export function formatTime(rfc3339: string): string {
  return rfc3339.slice(11, 16);
}
