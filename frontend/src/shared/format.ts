// "2026-12-20" → "20.12.2026". Без Date, чтобы часовой пояс браузера не сдвигал день.
export function formatDate(iso: string): string {
  return iso.split("-").reverse().join(".");
}
