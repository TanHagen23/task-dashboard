// Smoke-тест: вход под тремя ролями и обход всех разделов. Только чтение: ничего не создаёт и не меняет
// (поиск и фильтры меняют лишь адрес страницы).
//   npm run smoke
// Приложение должно быть запущено (npm run dev) на уже посеянной базе.
//
// Переменные окружения:
//   SMOKE_URL        адрес приложения, по умолчанию http://127.0.0.1:5173
//   SMOKE_PASSWORD   пароль демо-пользователей; по умолчанию SEED_PASSWORD из окружения или backend/.env.
//                    Без пароля тест использует быстрый вход по ролям, если сервер запущен с APP_ENV=dev
//   SMOKE_HEADED=1   показывать окно браузера
//   SMOKE_CHANNEL    msedge или chrome, если не установлен Chromium от Playwright (npx playwright install chromium)
//
// Что считается сбоем: ошибка в консоли браузера, необработанное исключение страницы, ответ API 4xx/5xx
// (кроме 401 от /api/auth/me до входа), видимый текст ошибки или тост-ошибка, горизонтальная прокрутка,
// любой изменяющий запрос, кроме входа и выхода (такой запрос блокируется и тоже считается сбоем).
import { chromium } from "playwright";
import { settings } from "./lib/env.mjs";

const BASE = (process.env.SMOKE_URL ?? "http://127.0.0.1:5173").replace(/\/$/, "");
const env = settings();
const PASSWORD = process.env.SMOKE_PASSWORD ?? env.SEED_PASSWORD;

// executor: быстрый вход (кнопка «Исполнитель») входит под одним из начальников отделов, поэтому логин задан явно
const ROLES = [
  { role: "chief", login: "chief", quick: "Начальник Службы" },
  { role: "assistant", login: "assistant", quick: "Помощник" },
  { role: "executor", login: "head_network", quick: "Исполнитель" },
];

const ALLOWED_WRITES = ["/api/auth/login", "/api/auth/dev-login", "/api/auth/logout"];
const ERROR_TEXT =
  /Не удалось|Сервер недоступен|Что-то пошло не так|Нет связи|Нет доступа к этому разделу|Страница не найдена|Поручение не найдено|Проект не найден/;

// списки, у которых есть карточки, и списки с вкладками (адреса меню)
const LISTS = new Set(["/assignments", "/projects", "/my"]);
const TABBED = new Set(["/assignments", "/my"]);
// списки с поиском и фильтрами в адресе: проверяется, что поиск не затирает фильтр, выбранный сразу после ввода
const SEARCHABLE = new Set(["/assignments", "/my", "/journal", "/projects"]);

const results = []; // { role, step, problems[] }

function fail(msg) {
  console.error(`\nОшибка: ${msg}`);
  process.exit(1);
}

async function checkReachable() {
  try {
    const res = await fetch(`${BASE}/api/healthz`, { signal: AbortSignal.timeout(5000) });
    if (!res.ok) fail(`${BASE}/api/healthz ответил ${res.status}: сервер или база не готовы`);
  } catch {
    fail(`приложение не отвечает на ${BASE}. Запустите npm run dev (или задайте SMOKE_URL) и повторите.`);
  }
}

/** Страница отрисовалась: загрузка закончилась, запросы затихли. */
async function settle(page) {
  await page.waitForFunction(() => !document.querySelector(".state-loading"), null, { timeout: 15000 });
  await page.waitForLoadState("networkidle", { timeout: 15000 }).catch(() => {});
}

/** Что на странице не так прямо сейчас (текст, тосты, прокрутка). */
async function pageProblems(page) {
  return page.evaluate((pattern) => {
    const out = [];
    const re = new RegExp(pattern);
    for (const el of document.querySelectorAll('[role="alert"], .state-error, .toast-error')) {
      const text = el.textContent?.trim();
      if (text) out.push(`сообщение об ошибке: «${text.slice(0, 120)}»`);
    }
    const body = document.querySelector("main")?.innerText ?? document.body.innerText;
    const m = re.exec(body);
    if (m) out.push(`текст ошибки на странице: «${m[0]}»`);
    const doc = document.documentElement;
    if (doc.scrollWidth > doc.clientWidth + 1) out.push(`горизонтальная прокрутка (${doc.scrollWidth} > ${doc.clientWidth})`);
    return out;
  }, ERROR_TEXT.source);
}

async function login(page, who) {
  await page.goto(`${BASE}/login`);
  await page.waitForSelector('input[name="login"]');
  if (PASSWORD) {
    await page.fill('input[name="login"]', who.login);
    await page.fill('input[name="password"]', PASSWORD);
    await page.click('button[type="submit"]');
  } else {
    const quick = page.locator('[data-testid="quick-login"] button', { hasText: who.quick });
    if (!(await quick.count())) {
      fail("нет пароля (SMOKE_PASSWORD или SEED_PASSWORD) и быстрого входа (нужен APP_ENV=dev на сервере)");
    }
    await quick.click();
  }
  await page.waitForSelector("nav.nav a", { timeout: 15000 });
}

async function runRole(browser, who) {
  const context = await browser.newContext({ viewport: { width: 1440, height: 900 }, locale: "ru-RU" });
  const page = await context.newPage();
  let problems = [];
  let loggedIn = false;

  page.on("console", (msg) => {
    // 4xx/5xx браузер пишет в консоль отдельной строкой; их мы ловим точнее, по ответам API
    if (msg.type() === "error" && !msg.text().startsWith("Failed to load resource")) problems.push(`консоль: ${msg.text().slice(0, 160)}`);
  });
  page.on("pageerror", (err) => problems.push(`исключение страницы: ${err.message.slice(0, 160)}`));
  page.on("response", (res) => {
    const url = new URL(res.url());
    if (!url.pathname.startsWith("/api/") || res.status() < 400) return;
    if (!loggedIn && url.pathname === "/api/auth/me" && res.status() === 401) return; // штатно: сессии ещё нет
    problems.push(`ответ ${res.status()} на ${res.request().method()} ${url.pathname}`);
  });
  // только чтение: всё, что меняет данные, кроме входа и выхода, не уходит на сервер
  await page.route("**/api/**", (route) => {
    const req = route.request();
    const path = new URL(req.url()).pathname;
    if (!["GET", "HEAD"].includes(req.method()) && !ALLOWED_WRITES.includes(path)) {
      problems.push(`запрещённый изменяющий запрос ${req.method()} ${path} (заблокирован)`);
      return route.abort();
    }
    return route.continue();
  });

  /** Шаг теста: действие, ожидание, проверка страницы, запись результата. */
  async function step(name, action) {
    problems = [];
    try {
      await action();
      await settle(page);
      problems.push(...(await pageProblems(page)));
    } catch (err) {
      problems.push(`шаг не выполнен: ${String(err.message).split("\n")[0]}`);
    }
    results.push({ role: who.role, step: name, problems: [...new Set(problems)] });
    problems = [];
  }

  await step("вход", async () => {
    await login(page, who);
    loggedIn = true;
  });
  if (!loggedIn) {
    await context.close();
    return;
  }

  // разделы берём из меню: у каждой роли свои
  const links = await page.locator("nav.nav a").evaluateAll((as) => as.map((a) => ({ href: a.getAttribute("href"), label: a.textContent.trim() })));
  for (const { href, label } of links) {
    await step(`раздел «${label}»`, async () => {
      await page.locator(`nav.nav a[href="${href}"]`).click();
      await page.waitForURL(`**${href}`);
      await page.locator("main h1").first().waitFor({ timeout: 15000 });
      // в демо-данных у этих списков есть записи: ждём, пока они появятся (иначе дальше проверять нечего)
      if (LISTS.has(href)) await page.locator(`main a[href^="${href}/"]`).first().waitFor({ timeout: 15000 });
      if (TABBED.has(href)) await page.locator("main button[aria-pressed]").first().waitFor({ timeout: 15000 });
    });

    // вкладки списка (со счётчиками): пройти каждую, это только фильтр
    const tabs = page.locator("main button[aria-pressed]");
    const tabCount = await tabs.count();
    for (let i = 0; i < tabCount; i++) {
      const tab = tabs.nth(i);
      const name = (await tab.innerText()).replace(/\s+/g, " ").trim();
      await step(`  вкладка «${name}» в «${label}»`, async () => {
        await tab.click();
      });
    }
    if (tabCount > 0) {
      // вернуться на первую вкладку и дождаться списка, иначе ссылку на карточку возьмём из старого
      await tabs.first().click();
      await page.waitForFunction(() => document.querySelector("main button[aria-pressed]")?.getAttribute("aria-pressed") === "true");
      await settle(page);
    }

    // поиск пишется в адрес с задержкой 300 мс; фильтр, выбранный сразу после ввода, не должен из адреса пропасть
    if (SEARCHABLE.has(href)) {
      await step(`  поиск и фильтр подряд в «${label}»`, async () => {
        const search = page.locator(".filter-bar input[type=search]");
        const select = page.locator(".filter-bar select").first();
        const value = await select.locator("option").nth(1).getAttribute("value");
        await search.fill("0"); // цифра есть в номерах, договорах и датах: список не пустой
        await select.selectOption(value); // сразу, не дожидаясь задержки поиска
        await page.waitForTimeout(900); // задержка поиска прошла, адрес записан
        const keys = await page.evaluate(() => [...new URL(location.href).searchParams.keys()]);
        if (!keys.includes("q")) problems.push(`в адресе нет поиска: ?${keys.join("&")}`);
        if (keys.filter((k) => k !== "q" && k !== "tab").length < 1) problems.push(`фильтр пропал из адреса: ?${keys.join("&")}`);
        await page.locator(".filter-reset").click(); // сброс возвращает чистый список для следующих шагов
        await page.waitForFunction(() => ![...new URL(location.href).searchParams.keys()].some((k) => k !== "tab"), null, { timeout: 5000 });
      });
    }

    // карточка: первая ссылка на поручение или проект из списка
    if (LISTS.has(href)) {
      const card = page.locator(`main a[href^="${href}/"]`).first();
      let to = "?";
      await step(`  карточка из списка «${label}»`, async () => {
        await card.waitFor({ state: "visible", timeout: 15000 });
        to = await card.getAttribute("href");
        await card.click();
        await page.waitForURL(`**${to}`);
        await page.locator("main h1, main h2").first().waitFor({ timeout: 15000 });
      });
    }
  }

  // карточки дашборда: число на карточке равно числу строк в списке по её ссылке (обе стороны считают по одним группам)
  if (who.role === "chief") {
    for (const id of ["in_progress", "in_review", "overdue", "done"]) {
      await step(`  карточка дашборда «${id}»: число равно строкам списка`, async () => {
        await page.locator('nav.nav a[href="/dashboard"]').click();
        const card = page.locator(`[data-testid="stat-${id}"]`);
        await card.waitFor({ state: "visible", timeout: 15000 });
        const shown = Number((await card.locator(".stat-value").innerText()).trim());
        await card.click();
        await page.waitForURL("**/assignments**");
        // список подгружается после перехода: ждём нужное число строк, а не любое
        const count = () => document.querySelectorAll("main tbody tr:not(.data-table-empty)").length;
        await page.waitForFunction((n) => document.querySelectorAll("main tbody tr:not(.data-table-empty)").length === n, shown, { timeout: 8000 }).catch(() => {});
        const rows = await page.evaluate(count);
        if (rows !== shown) problems.push(`на карточке ${shown}, в списке ${rows} строк`);
      });
    }
  }

  await step("колокольчик", async () => {
    await page.locator(".bell-button").click();
    await page.locator(".bell-menu").waitFor({ state: "visible" });
    await page.keyboard.press("Escape");
  });

  await step("меню пользователя и выход", async () => {
    await page.locator('button[aria-haspopup="menu"]').last().click();
    await page.getByRole("menuitem", { name: "Выйти" }).click();
    await page.waitForURL("**/login");
  });
  loggedIn = false;
  await context.close();
}

await checkReachable();
const browser = await chromium.launch({
  headless: process.env.SMOKE_HEADED !== "1",
  channel: process.env.SMOKE_CHANNEL || undefined,
}).catch((err) => fail(`не запустился браузер: ${String(err.message).split("\n")[0]}\nУстановите: npx playwright install chromium (или задайте SMOKE_CHANNEL=msedge)`));

try {
  for (const who of ROLES) {
    console.log(`\n${who.role} (${PASSWORD ? who.login : "быстрый вход"})`);
    const from = results.length;
    await runRole(browser, who);
    for (const r of results.slice(from)) {
      console.log(`  ${r.problems.length ? "✗" : "✓"} ${r.step}`);
      for (const p of r.problems) console.log(`      - ${p}`);
    }
  }
} finally {
  await browser.close();
}

const bad = results.filter((r) => r.problems.length);
console.log(`\nШагов: ${results.length}, с проблемами: ${bad.length}`);
if (bad.length) {
  console.log("SMOKE: СБОЙ");
  process.exit(1);
}
console.log("SMOKE: ОК");
