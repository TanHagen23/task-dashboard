import type { CSSProperties } from "react";

// Число, которое умеет «пересчитываться» средствами CSS (стили .count в app.css).
// Настоящее значение остаётся текстом (для чтения с экрана и копирования), видимое рисует CSS-счётчик.
export function Count({ value }: { value: number }) {
  return (
    <span className="count" style={{ "--count": value } as CSSProperties}>
      <span className="count-value">{value}</span>
    </span>
  );
}
