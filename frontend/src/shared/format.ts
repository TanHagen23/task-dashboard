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

// "2026-12-17T14:05:09+05:00" → "17.12.2026 14:05" (время Службы, как пришло с сервера).
export function formatDateTime(rfc3339: string): string {
  return `${formatDate(rfc3339.slice(0, 10))} ${formatTime(rfc3339)}`;
}

// Форма слова по числу: 1 раз, 2 раза, 5 раз, 11 раз, 21 раз, 22 раза.
export function ruPlural(n: number, one: string, few: string, many: string): string {
  const mod100 = n % 100;
  const mod10 = n % 10;
  if (mod100 >= 11 && mod100 <= 14) return many;
  if (mod10 === 1) return one;
  if (mod10 >= 2 && mod10 <= 4) return few;
  return many;
}
