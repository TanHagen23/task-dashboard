import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// В разработке запросы /api идут на Go-сервер, так браузеру не нужен CORS.
export default defineConfig({
  plugins: [react()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    proxy: { "/api": "http://127.0.0.1:8080" },
  },
});
