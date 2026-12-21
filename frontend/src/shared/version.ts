// Номер версии берётся из frontend/package.json — единственное место, где его меняют.
// Vite подставляет только это поле, остальной package.json в сборку не попадает.
export { version as APP_VERSION } from "../../package.json";
