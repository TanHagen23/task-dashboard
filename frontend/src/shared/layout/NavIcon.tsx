import type { Section } from "../../auth/roles";

// Контурные значки 24×24: цвет берут от текста пункта (currentColor), размер задаёт CSS.
const paths: Record<Section["icon"] | "menu" | "close" | "user" | "logout", string> = {
  dashboard: "M4 4h6v7H4zM14 4h6v4h-6zM14 12h6v8h-6zM4 15h6v5H4z",
  assignments: "M7 3h7l5 5v13H7zM14 3v5h5M10 12h6M10 16h6",
  projects: "M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z",
  my: "M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18M8 12.5l2.5 2.5L16 9.5",
  menu: "M4 7h16M4 12h16M4 17h16",
  close: "M6 6l12 12M18 6L6 18",
  user: "M12 12a4 4 0 1 0 0-8a4 4 0 1 0 0 8M4.5 20a7.5 7.5 0 0 1 15 0",
  logout: "M9 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h3M16 16l4-4-4-4M20 12H10",
};

export function NavIcon({ name }: { name: keyof typeof paths }) {
  return (
    <svg className="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
      <path d={paths[name]} />
    </svg>
  );
}
