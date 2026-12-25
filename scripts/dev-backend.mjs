// Запуск бэкенда для разработки: npm run dev:backend (его же запускает npm run dev).
//
// Зачем вместо «go run»: на Windows go run запускает собранный app.exe дочерним процессом, и если убить
// только go run (закрыли терминал, остановили родителя), app.exe остаётся и держит порт 8080.
// Следующий запуск падает с «address already in use».
//
// Что делает скрипт:
//   1. собирает backend/bin/app и запускает его сам, без посредника;
//   2. при Ctrl+C даёт серверу мягко остановиться, затем убивает своего потомка (всё дерево) и ждёт,
//      пока порт освободится;
//   3. если порт занят, а владелец — зависший процесс от нашего прошлого запуска (его pid записан
//      в backend/bin/dev-backend.pid), останавливает его; чужие процессы не трогает, а называет их и выходит.
import { spawn, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import net from "node:net";
import { join } from "node:path";
import { BACKEND, settings } from "./lib/env.mjs";

const WIN = process.platform === "win32";
const BIN_DIR = join(BACKEND, "bin");
const BIN = join(BIN_DIR, WIN ? "app.exe" : "app");
const PID_FILE = join(BIN_DIR, "dev-backend.pid");
const GRACE_MS = 6000; // сервер сам гасится за 5 с (http.Server.Shutdown в cmd/app)
const PORT_WAIT_MS = 10000;

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const log = (msg) => console.log(`[dev-backend] ${msg}`);

function listenAddr() {
  const addr = settings().HTTP_ADDR || "127.0.0.1:8080";
  const i = addr.lastIndexOf(":");
  return { host: addr.slice(0, i) || "127.0.0.1", port: Number(addr.slice(i + 1)), text: addr };
}

/** Свободен ли порт: пробуем занять его сами. */
function portFree({ host, port }) {
  return new Promise((resolve) => {
    const srv = net.createServer();
    srv.once("error", () => resolve(false));
    srv.listen({ host, port, exclusive: true }, () => srv.close(() => resolve(true)));
  });
}

async function waitPortFree(addr, ms) {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if (await portFree(addr)) return true;
    await sleep(200);
  }
  return portFree(addr);
}

/** pid процесса, который слушает порт (или null). */
function portOwner(port) {
  if (WIN) {
    const out = spawnSync("netstat", ["-ano", "-p", "tcp"], { encoding: "utf8" }).stdout ?? "";
    for (const line of out.split(/\r?\n/)) {
      const m = line.trim().split(/\s+/);
      if (m[0] === "TCP" && m[3] === "LISTENING" && m[1].endsWith(`:${port}`)) return Number(m[4]);
    }
    return null;
  }
  const out = spawnSync("lsof", ["-t", "-i", `TCP:${port}`, "-sTCP:LISTEN"], { encoding: "utf8" }).stdout ?? "";
  return Number(out.split(/\s+/)[0]) || null;
}

function processName(pid) {
  if (WIN) {
    const out = spawnSync("tasklist", ["/FI", `PID eq ${pid}`, "/FO", "CSV", "/NH"], { encoding: "utf8" }).stdout ?? "";
    return out.split(",")[0]?.replace(/"/g, "").trim() || "неизвестный процесс";
  }
  return spawnSync("ps", ["-p", String(pid), "-o", "comm="], { encoding: "utf8" }).stdout.trim() || "неизвестный процесс";
}

function alive(pid) {
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}

/** Убить процесс вместе с потомками. */
function killTree(pid) {
  if (WIN) spawnSync("taskkill", ["/PID", String(pid), "/T", "/F"], { stdio: "ignore" });
  else {
    try {
      process.kill(pid, "SIGKILL");
    } catch {
      /* уже нет */
    }
  }
}

function readPidFile() {
  try {
    return Number(readFileSync(PID_FILE, "utf8").trim()) || null;
  } catch {
    return null;
  }
}

async function ensurePortFree(addr) {
  if (await portFree(addr)) return;
  const owner = portOwner(addr.port);
  const ours = readPidFile();
  if (owner && ours && owner === ours) {
    log(`порт ${addr.port} держит наш зависший процесс от прошлого запуска (pid ${owner}): останавливаю`);
    killTree(owner);
    if (await waitPortFree(addr, PORT_WAIT_MS)) {
      rmSync(PID_FILE, { force: true });
      return;
    }
  } else if (await waitPortFree(addr, 2000)) {
    return; // прошлый запуск как раз освобождал порт
  }
  const who = owner ? `процесс ${processName(owner)} (pid ${owner})` : "неизвестный процесс";
  console.error(
    `[dev-backend] порт ${addr.text} занят: ${who}. Это не наш запуск, поэтому я его не трогаю.\n` +
      `Остановите его сами или задайте другой адрес: HTTP_ADDR=127.0.0.1:8081 (и прокси в frontend/vite.config.ts).`,
  );
  process.exit(1);
}

function build() {
  mkdirSync(BIN_DIR, { recursive: true });
  log("сборка backend/bin/app …");
  const r = spawnSync("go", ["build", "-o", BIN, "./cmd/app"], { cwd: BACKEND, stdio: "inherit" });
  if (r.status !== 0) {
    console.error("[dev-backend] сборка не удалась");
    process.exit(r.status ?? 1);
  }
}

async function main() {
  const addr = listenAddr();
  await ensurePortFree(addr);
  build();

  // cwd = backend: там лежит .env
  const child = spawn(BIN, ["serve"], { cwd: BACKEND, stdio: "inherit" });
  writeFileSync(PID_FILE, String(child.pid));
  let exited = false;
  let code = 0;
  const done = new Promise((resolve) => {
    child.on("exit", (c, signal) => {
      exited = true;
      code = c ?? (signal ? 1 : 0);
      resolve();
    });
    child.on("error", (err) => {
      console.error(`[dev-backend] не удалось запустить сервер: ${err.message}`);
      exited = true;
      code = 1;
      resolve();
    });
  });

  let stopping = false;
  async function stop(reason) {
    if (stopping) {
      // второй Ctrl+C: не ждём
      log("повторный сигнал: останавливаю сразу");
      if (!exited) killTree(child.pid);
      return;
    }
    stopping = true;
    log(`${reason}: останавливаю сервер`);
    if (!exited) {
      // В консоли Windows Ctrl+C получает и сервер, и мы; на других системах передаём сигнал сами.
      if (!WIN) child.kill("SIGINT");
      await Promise.race([done, sleep(GRACE_MS)]);
      if (!exited) {
        log("сервер не остановился сам, завершаю принудительно");
        killTree(child.pid);
        await Promise.race([done, sleep(2000)]);
      }
    }
    if (await waitPortFree(addr, PORT_WAIT_MS)) log(`порт ${addr.port} свободен`);
    else log(`порт ${addr.port} всё ещё занят: ${processName(portOwner(addr.port) ?? 0)}`);
    rmSync(PID_FILE, { force: true });
    process.exit(code);
  }
  for (const sig of ["SIGINT", "SIGTERM", "SIGHUP", "SIGBREAK"]) process.on(sig, () => void stop(`получен ${sig}`));

  await done;
  if (!stopping) {
    // сервер завершился сам (например, упала миграция): просто выходим с его кодом
    rmSync(PID_FILE, { force: true });
    log(`сервер завершился, код ${code}`);
    process.exit(code);
  }
}

if (!existsSync(BACKEND)) {
  console.error("не найдена папка backend");
  process.exit(1);
}
main().catch((err) => {
  console.error("[dev-backend]", err);
  process.exit(1);
});
