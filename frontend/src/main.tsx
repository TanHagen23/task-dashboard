import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "@fontsource/inter/400.css"; // файлы включают cyrillic-ext: понадобится для таджикских Ғ Қ Ҳ Ҷ Ӣ Ӯ
import "@fontsource/inter/500.css";
import "@fontsource/inter/600.css";
import "@fontsource/inter/700.css";
import "./shared/theme/theme.css";
import "./shared/theme/app.css";
import { App } from "./App";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
