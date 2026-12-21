import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// В разработке запросы /api идут на Go-сервер, так браузеру не нужен CORS.
// changeOrigin: false — прокси не подменяет Host, и проверка Origin на сервере
// (middleware.SameOrigin) видит тот же адрес, что и браузер.
export default defineConfig({
  plugins: [react()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    proxy: { "/api": { target: "http://127.0.0.1:8080", changeOrigin: false } },
  },
});
