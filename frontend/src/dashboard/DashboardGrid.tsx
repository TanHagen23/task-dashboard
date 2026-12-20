import { useEffect, useState, type ReactNode } from "react";

// Дольше самой поздней анимации появления (задержка 360 мс + 700 мс).
const INTRO_MS = 1500;

// Класс intro включает анимации появления только при первом показе. Потом он снимается,
// поэтому обновление данных раз в 15 секунд их не повторяет.
export function DashboardGrid({ children }: { children: ReactNode }) {
  const [intro, setIntro] = useState(true);
  useEffect(() => {
    const timer = window.setTimeout(() => setIntro(false), INTRO_MS);
    return () => window.clearTimeout(timer);
  }, []);
  return <div className={intro ? "dashboard intro" : "dashboard"}>{children}</div>;
}
