// Smoke-тест: вход под четырьмя ролями (начальник Службы, помощник, исполнитель, администратор) и обход всех разделов. Только чтение: ничего не создаёт и не меняет
// (поиск и фильтры меняют лишь адрес страницы).
//   npm run smoke
// Приложение должно быть запущено (npm run dev) на уже посеянной базе.
//
// Переменные окружения:
//   SMOKE_URL        адрес приложения, по умолчанию http://127.0.0.1:5173
//   SMOKE_PASSWORD   пароль демо-пользователей; по умолчанию SEED_PASSWORD из окружения или backend/.env.
//                    Без пароля тест использует быстрый вход по ролям, если сервер запущен с APP_ENV=dev
//   SMOKE_LANGS      ru,tj (по умолчанию оба) или ru
//   SMOKE_HEADED=1   показывать окно браузера
//   SMOKE_CHANNEL    msedge или chrome, если не установлен Chromium от Playwright (npx playwright install chromium)
//
// Каждая роль проходит на 1440 (десктоп) и на 390 (телефон: меню выезжает по кнопке, у каждой страницы проверяются
// зоны нажатия не ниже 44 px) и на двух языках: русском и таджикском (ТҶ). Таджикский обход начинается с переключения
// языка на странице входа, потом тот же обход разделов. SMOKE_LANGS=ru пропускает таджикский (быстрый прогон).
// На каждой странице проверяется, что на экран не попал «сырой» ключ словаря (nav.users) и, в таджикском режиме,
// русская строка интерфейса (данные, введённые людьми, и сид остаются по-русски и не считаются).
//
// Что считается сбоем: ошибка в консоли браузера, необработанное исключение страницы, ответ API 4xx/5xx
// (кроме 401 от /api/auth/me до входа), видимый текст ошибки или тост-ошибка, горизонтальная прокрутка,
// любой изменяющий запрос, кроме входа и выхода (такой запрос блокируется и тоже считается сбоем).
import { chromium } from "playwright";
import { settings } from "./lib/env.mjs";
import { flatten, loadDicts } from "./lib/i18n.mjs";

const BASE = (process.env.SMOKE_URL ?? "http://127.0.0.1:5173").replace(/\/$/, "");
const env = settings();
const PASSWORD = process.env.SMOKE_PASSWORD ?? env.SEED_PASSWORD;

// executor: быстрый вход (кнопка «Исполнитель») входит под одним из начальников отделов, поэтому логин задан явно.
// quick — номер кнопки быстрого входа (порядок как в LoginPage: chief, assistant, executor, admin; подписи зависят от языка).
const ROLES = [
  { role: "chief", login: "chief", quick: 0 },
  { role: "assistant", login: "assistant", quick: 1 },
  { role: "executor", login: "head_network", quick: 2 },
  // администратор: только «Пользователи»; список и страница пользователя читаются, окна открываются и закрываются, ничего не создаётся
  { role: "admin", login: "admin", quick: 3 },
];

const LANGS = (process.env.SMOKE_LANGS ?? "ru,tj").split(",").map((s) => s.trim()).filter((s) => s === "ru" || s === "tj");
const HTML_LANG = { ru: "ru", tj: "tg" };

// подписи, на которые опираются шаги (остальное находится по атрибутам и не зависит от языка)
const TEXT = {
  ru: { newAssignment: "Новое поручение", add: "Добавить", showPassword: "Показать пароль", logout: "Выйти", chiefOfDept: "Начальник отдела", executor: "Исполнитель" },
  tj: { newAssignment: "Супориши нав", add: "Илова кардан", showPassword: "Нишон додани парол", logout: "Баромадан", chiefOfDept: "Сардори шӯъба", executor: "Иҷрокунанда" },
};

// словари: «сырые» ключи и русские строки интерфейса, которым нечего делать на таджикском экране
const dicts = await loadDicts();
const ruFlat = flatten(dicts.ru);
const tjFlat = flatten(dicts.tj);
const RAW_KEY = new RegExp(`\\b(?:${Object.keys(dicts.ru).join("|")})\\.[A-Za-z_]+(?:\\.[A-Za-z_]+)*\\b`);
const RU_ONLY = [...ruFlat]
  .filter(([key, v]) => !v.includes("{") && /[А-Яа-яЁё]/.test(v) && tjFlat.get(key) !== v)
  .map(([, v]) => v);

const ALLOWED_WRITES = ["/api/auth/login", "/api/auth/dev-login", "/api/auth/logout"];
const ERROR_TEXT =
  /Не удалось|Сервер недоступен|Что-то пошло не так|Нет связи|Нет доступа к этому разделу|Страница не найдена|Поручение не найдено|Проект не найден|Маълумот бор карда нашуд|Сервер дастнорас|Чизе хато рафт|Бо сервер алоқа нест|Ба ин бахш дастрасӣ нест|Саҳифа ёфт нашуд|Супориш ёфт нашуд|Лоиҳа ёфт нашуд/;

// списки, у которых есть карточки, и списки с вкладками (адреса меню)
const LISTS = new Set(["/assignments", "/projects", "/my", "/users"]);
const TABBED = new Set(["/assignments", "/my"]);
// списки с поиском и фильтрами в адресе: проверяется, что поиск не затирает фильтр, выбранный сразу после ввода
const SEARCHABLE = new Set(["/assignments", "/my", "/journal", "/projects", "/users"]);
// что вводить в поиск: цифра есть в номерах, договорах и датах, а в «Пользователях» ищут по ФИО или логину
const SEARCH_TERM = { "/users": "a" };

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

/** Что на странице не так прямо сейчас (текст, тосты, прокрутка, сырые ключи, русские вставки в таджикском). */
async function pageProblems(page, lang = "ru") {
  const found = await page.evaluate(
    ({ pattern, rawKey, ruOnly, tj }) => {
      const out = [];
      const text = document.body.innerText;
      const raw = new RegExp(rawKey).exec(text);
      if (raw) out.push(`на экране ключ словаря «${raw[0]}»`);
      if (tj) {
        const lines = text.split(/\n+/).map((x) => x.trim());
        const leaks = ruOnly.filter((v) => (v.length >= 14 ? text.includes(v) : lines.includes(v)));
        if (leaks.length) out.push(`русский текст в таджикском интерфейсе: «${leaks.slice(0, 3).join("», «")}»`);
        if (document.documentElement.lang !== "tg") out.push(`lang у html: ${document.documentElement.lang}, ожидалось tg`);
      } else if (document.documentElement.lang !== "ru") out.push(`lang у html: ${document.documentElement.lang}, ожидалось ru`);
      return out;
    },
    { pattern: ERROR_TEXT.source, rawKey: RAW_KEY.source, ruOnly: RU_ONLY, tj: lang === "tj" },
  );
  return [...found, ...(await pageErrors(page))];
}

async function pageErrors(page) {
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
  if (page.__lang === "tj") await chooseOnLogin(page);
  if (PASSWORD) {
    await page.fill('input[name="login"]', who.login);
    await page.fill('input[name="password"]', PASSWORD);
    await page.click('button[type="submit"]');
  } else {
    const quick = page.locator('[data-testid="quick-login"] button').nth(who.quick);
    if (!(await quick.count())) {
      fail("нет пароля (SMOKE_PASSWORD или SEED_PASSWORD) и быстрого входа (нужен APP_ENV=dev на сервере)");
    }
    await quick.click();
  }
  await page.waitForSelector("nav.nav a", { state: "attached", timeout: 15000 }); // на телефоне меню спрятано
}

const TAP_MIN = 44;

/** Язык выбирают на самой странице входа (запоминается в localStorage, дальше он тот же). */
async function chooseOnLogin(page) {
  await page.locator('.center-lang [data-lang="tj"]').click();
  await page.waitForFunction(() => document.documentElement.lang === "tg");
}

/** Видимые кнопки, значки и ссылки ниже 44 px (поля ввода на телефоне уже 44). Возвращает короткие описания. */
const smallTargets = () => {
  const out = [];
  for (const e of document.querySelectorAll("a, button, [role=menuitem], summary, [role=button]")) {
    if (e.closest(".sr-only") || e.classList.contains("skip-link")) continue;
    const cs = getComputedStyle(e);
    if (cs.visibility === "hidden" || cs.display === "none") continue;
    const r = e.getBoundingClientRect();
    if (!r.width || !r.height) continue;
    const iconOnly = e.matches("button.icon-button, a.icon-button");
    if (r.height < 43.5 || (iconOnly && r.width < 43.5)) {
      const name = (e.getAttribute("aria-label") || e.textContent || "").trim().replace(/\s+/g, " ").slice(0, 30);
      out.push(`${e.tagName.toLowerCase()} «${name}» ${Math.round(r.width)}×${Math.round(r.height)}`);
    }
  }
  return [...new Set(out)];
};

async function runRole(browser, who, mobile = false, lang = "ru") {
  const tag = `${who.role}${mobile ? " (390)" : ""}${lang === "tj" ? " [ТҶ]" : ""}`;
  const L = TEXT[lang];
  const context = await browser.newContext({ viewport: mobile ? { width: 390, height: 844 } : { width: 1440, height: 900 }, locale: "ru-RU" });
  const page = await context.newPage();
  page.__lang = lang;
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
      problems.push(...(await pageProblems(page, lang)));
    } catch (err) {
      problems.push(`шаг не выполнен: ${String(err.message).split("\n")[0]}`);
    }
    results.push({ role: tag, step: name, problems: [...new Set(problems)] });
    problems = [];
  }

  /** Пункт меню: на телефоне меню сначала выезжает по кнопке в шапке. */
  const openSection = async (href) => {
    if (mobile) await page.locator('button[aria-controls="app-menu"]').click();
    await page.locator(`nav.nav a[href="${href}"]`).click();
  };

  await step("вход", async () => {
    // на странице входа оба поля помечены «*» и есть пояснение
    await page.goto(`${BASE}/login`);
    await page.waitForSelector('input[name="login"]');
    const marks = await page.locator(".login-card .required-mark").count();
    if (marks !== 2) problems.push(`на странице входа звёздочек ${marks}, ожидалось 2`);
    if ((await page.locator(".login-card .hint").count()) !== 1) problems.push("на странице входа нет строки «* — обязательное поле»");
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
      await openSection(href);
      await page.waitForURL(`**${href}`);
      await page.locator("main h1").first().waitFor({ timeout: 15000 });
      // в демо-данных у этих списков есть записи: ждём, пока они появятся (иначе дальше проверять нечего)
      if (LISTS.has(href)) await page.locator(`main a[href^="${href}/"]`).first().waitFor({ timeout: 15000 });
      if (TABBED.has(href)) await page.locator("main button[aria-pressed]").first().waitFor({ timeout: 15000 });
    });

    if (mobile) {
      await step(`  зоны нажатия не ниже ${TAP_MIN} px в «${label}»`, async () => {
        for (const s of await page.evaluate(smallTargets)) problems.push(`мала зона нажатия: ${s}`);
      });
    }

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
        await search.waitFor({ state: "visible", timeout: 15000 });
        const select = page.locator(".filter-bar select").first();
        if (mobile) await page.locator(".filter-toggle").click(); // на телефоне фильтры в раскрывающемся блоке
        const value = await select.locator("option").nth(1).getAttribute("value");
        await search.fill(SEARCH_TERM[href] ?? "0");
        await select.selectOption(value); // сразу, не дожидаясь задержки поиска
        await page.waitForTimeout(900); // задержка поиска прошла, адрес записан
        const keys = await page.evaluate(() => [...new URL(location.href).searchParams.keys()]);
        if (!keys.includes("q")) problems.push(`в адресе нет поиска: ?${keys.join("&")}`);
        if (keys.filter((k) => k !== "q" && k !== "tab").length < 1) problems.push(`фильтр пропал из адреса: ?${keys.join("&")}`);
        await page.locator(".filter-reset").click(); // сброс возвращает чистый список для следующих шагов
        await page.waitForFunction(() => ![...new URL(location.href).searchParams.keys()].some((k) => k !== "tab"), null, { timeout: 5000 });
        // список перечитывается без фильтров: дальше шаги берут ссылку на карточку из свежего списка, а не из отфильтрованного
        await page.waitForTimeout(400);
        await page.waitForFunction(() => !document.querySelector('[aria-busy="true"]'), null, { timeout: 8000 });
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
        await openSection("/dashboard");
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

  // журнал: у проекта значения «было → стало», у исполнителя подпись роли «Начальник отдела»
  if (!mobile && (who.role === "chief" || who.role === "assistant")) {
    await step("журнал: значения проекта и роль «Начальник отдела»", async () => {
      // записи отбираются фильтром: новые события (в том числе от других проверок) уводят их с первой страницы
      const rowsOf = async (action) => {
        await page.goto(`${BASE}/journal?action=${action}`);
        await page.locator("main tbody tr").first().waitFor({ timeout: 15000 });
        return page.locator("main tbody tr").evaluateAll((trs) =>
          trs.map((tr) => ({ details: tr.querySelector("td:last-child")?.textContent ?? "", who: tr.querySelector("td:nth-child(2)")?.textContent ?? "" })),
        );
      };
      const project = await rowsOf("project_updated");
      for (const r of project) if (!r.details.includes("→")) problems.push(`у «Проект изменён» нет «было → стало»: «${r.details.trim()}»`);
      const progress = await rowsOf("order_progress_changed"); // это делает исполнитель
      if (!progress.some((r) => r.who.includes(L.chiefOfDept))) problems.push(`у исполнителя нет подписи «${L.chiefOfDept}»`);
      if (progress.some((r) => new RegExp(`${L.executor}$`).test(r.who.trim()))) problems.push(`у исполнителя осталась подпись «${L.executor}»`);
    });
  }

  // страница журнала за последней (адрес остался от прежнего фильтра): сервер отдаёт последнюю, «пусто» не показывается
  if (who.role === "chief" || who.role === "assistant") {
    await step("журнал: страница за последней сжимается до последней", async () => {
      await page.goto(`${BASE}/journal?page=99`);
      await page.locator("main tbody tr").first().waitFor({ timeout: 15000 });
      if (await page.locator("main .empty-state, main .data-table-empty").count()) problems.push("страница журнала за последней показана как «пусто»");
      const shown = Number(new URL(page.url()).searchParams.get("page") ?? "1");
      if (shown >= 99) problems.push(`адрес остался ?page=${shown}`);
    });
  }

  // списки поручений: ответственный (имя и отдел), «кто дал» и дата поручения; отдельной колонки «Отдел» у начальника и помощника нет
  if (who.role !== "admin") {
    await step("список поручений: ответственный, кто дал и дата поручения", async () => {
      const D = lang === "tj" ? tjFlat : ruFlat;
      await page.goto(`${BASE}${who.role === "executor" ? "/my" : "/assignments"}`);
      await page.locator("main tbody tr:not(.data-table-empty) td.col-given").first().waitFor({ timeout: 15000 });
      const rows = await page.locator("main tbody tr:not(.data-table-empty)").evaluateAll((trs) =>
        trs.map((tr) => ({
          given: tr.querySelector("td.col-given .cell-person")?.textContent?.trim() ?? "",
          date: tr.querySelector("td.col-given small")?.textContent?.trim() ?? "",
          assignee: tr.querySelector("td.col-assignee .cell-person")?.textContent?.trim() ?? "",
          department: tr.querySelector("td.col-assignee .cell-department")?.textContent?.trim() ?? "",
        })),
      );
      for (const r of rows) {
        if (!r.given || !/^\d{2}\.\d{2}\.\d{4}$/.test(r.date)) problems.push(`в строке нет «кто дал» или даты поручения: «${r.given}» «${r.date}»`);
        if (who.role !== "executor" && (!r.assignee || !r.department)) problems.push("в строке нет ответственного или отдела");
      }
      if (!mobile) {
        const heads = (await page.locator("main thead th").allInnerTexts()).map((h) => h.trim().toLowerCase());
        const has = (key) => heads.includes(D.get(key).toLowerCase());
        if (!has("assignment.givenByOn")) problems.push("нет колонки «Кто дал · дата поручения»");
        if (who.role !== "executor" && !has("assignment.assignee")) problems.push("нет колонки «Ответственный»");
        if (has("assignment.department")) problems.push("осталась отдельная колонка «Отдел»");
      }
    });
  }

  // автообновление: список поручений сам перечитывается через 15 секунд (запрос уходит без действий человека)
  if (!mobile && who.role === "chief") {
    await step("автообновление: список перечитывается сам раз в 15 с", async () => {
      await page.goto(`${BASE}/assignments`);
      await page.locator("main tbody tr:not(.data-table-empty)").first().waitFor({ timeout: 15000 });
      const again = page.waitForRequest((r) => r.method() === "GET" && /\/api\/assignments(\?|$)/.test(r.url()), { timeout: 20000 });
      await again.catch(() => problems.push("за 20 с список не перечитался сам"));
    });
  }

  // карточка проекта: поле «Срок договора» (необязательное, без срока — «не указано»)
  if (who.role === "chief" || who.role === "assistant") {
    await step("карточка проекта: срок договора", async () => {
      const D = lang === "tj" ? tjFlat : ruFlat;
      await page.goto(`${BASE}/projects`);
      const link = page.locator('main a[href^="/projects/"]').first();
      await link.waitFor({ timeout: 15000 });
      await link.click();
      await page.locator("main dl.fields").waitFor({ timeout: 15000 });
      const labels = (await page.locator("main dl.fields dt").allInnerTexts()).map((s) => s.trim());
      if (!labels.includes(D.get("project.contractUntil"))) problems.push("в карточке проекта нет поля «Срок договора»");
    });
  }

  // окно «Новое поручение» (только открыть и закрыть): «*» у сути, ответственного и срока, которые человек вводит сам;
  // «Кто дал» подставлено (начальник Службы один) и «Проект» по желанию — без неё
  if (who.role === "assistant") {
    await step("окно «Новое поручение»: звёздочки у обязательных полей", async () => {
      await openSection("/assignments");
      await page.getByRole("button", { name: L.newAssignment }).click();
      const dialog = page.locator('[role="dialog"]');
      await dialog.locator('select[data-field="assignee"] option').nth(1).waitFor({ state: "attached", timeout: 15000 });
      const starred = await dialog.locator(".field-wrap").evaluateAll((ws) =>
        ws.filter((w) => w.querySelector(".required-mark")).map((w) => w.querySelector("[data-field]").getAttribute("data-field")),
      );
      if (starred.join() !== "title,assignee,due") problems.push(`звёздочки у полей: ${starred.join() || "нет"}, ожидались title,assignee,due`);
      const givenBy = dialog.locator('select[data-field="givenBy"]');
      if ((await givenBy.inputValue()) === "") problems.push("«Кто дал» не подставлено (в демо один начальник Службы)");
      if (await dialog.locator(".field-wrap:has([data-field=givenBy]) .required-mark").count()) problems.push("у подставленного «Кто дал» осталась звёздочка");
      const notAria = await dialog.locator(".field-wrap:has(.required-mark) [data-field]:not([aria-required=true])").count();
      if (notAria) problems.push("у обязательного поля нет aria-required");
      if (await dialog.locator("[required]").count()) problems.push("у поля поставлен атрибут required");
      if ((await dialog.locator(".required-note").count()) !== 1) problems.push("в окне нет строки «* — обязательное поле»");
      await page.keyboard.press("Escape");
      await dialog.waitFor({ state: "detached" });
    });
  }

  // окно «Новый пользователь» (только открыть и закрыть): «*» у ФИО, логина, пароля, повтора и роли; отдел — только у начальника отдела
  if (who.role === "admin") {
    await step("окно «Новый пользователь»: звёздочки, пароль скрыт, отдел только у начальника отдела", async () => {
      await openSection("/users");
      await page.getByRole("button", { name: L.add }).click();
      const dialog = page.locator('[role="dialog"]');
      await dialog.locator('input[data-field="fullName"]').waitFor({ state: "visible", timeout: 15000 });
      const starred = () =>
        dialog.locator(".field-wrap").evaluateAll((ws) =>
          ws.filter((w) => w.querySelector(".required-mark")).map((w) => w.querySelector("[data-field]").getAttribute("data-field")),
        );
      if ((await starred()).join() !== "fullName,login,password,passwordRepeat,role") problems.push(`звёздочки у полей: ${(await starred()).join() || "нет"}`);
      const type = (name) => dialog.locator(`input[data-field="${name}"]`).getAttribute("type");
      if ((await type("password")) !== "password" || (await type("passwordRepeat")) !== "password") problems.push("пароль не скрыт по умолчанию");
      await dialog.getByRole("button", { name: L.showPassword }).first().click();
      if ((await type("password")) !== "text") problems.push("«показать пароль» не показывает пароль");
      if (await dialog.locator('select[data-field="department"]').isEnabled()) problems.push("отдел доступен до выбора роли «Начальник отдела»");
      await dialog.locator('select[data-field="role"]').selectOption("executor");
      if (!(await dialog.locator(".field-wrap:has([data-field=department]) .required-mark").count())) problems.push("у начальника отдела нет «*» у отдела");
      if ((await dialog.locator('[data-field="password"][aria-required=true]').count()) !== 1) problems.push("у пароля нет aria-required");
      await page.keyboard.press("Escape");
      await dialog.waitFor({ state: "detached" });
    });
  }

  // у администратора нет поручений, и колокольчика в шапке нет
  if (who.role !== "admin") {
    await step("колокольчик", async () => {
      await page.locator(".bell-button").click();
      await page.locator(".bell-menu").waitFor({ state: "visible" });
      await page.keyboard.press("Escape");
    });
  } else {
    await step("у администратора нет колокольчика, меню только «Пользователи»", async () => {
      if (await page.locator(".bell-button").count()) problems.push("у администратора есть колокольчик");
      const hrefs = await page.locator("nav.nav a").evaluateAll((as) => as.map((a) => a.getAttribute("href")));
      if (hrefs.join() !== "/users") problems.push(`меню администратора: ${hrefs.join()}`);
    });
  }

  // переключатель языка: на десктопе в шапке, на телефоне в меню пользователя; выбор запоминается, адрес и сессия остаются
  await step("язык: переключение РУ ↔ ТҶ без перезагрузки", async () => {
    const other = lang === "ru" ? "tj" : "ru";
    const switchTo = async (l) => {
      if (mobile) {
        await page.locator('button[aria-haspopup="menu"]').last().click();
        await page.locator(`.user-menu [data-lang="${l}"]`).click();
      } else {
        await page.locator(`.topbar .lang-switch [data-lang="${l}"]`).click();
      }
      await page.waitForFunction((x) => document.documentElement.lang === x, HTML_LANG[l]);
      await settle(page);
    };
    const url = page.url();
    await page.evaluate(() => (window.__smokeMarker = 1));
    await switchTo(other);
    if ((await page.evaluate(() => window.__smokeMarker)) !== 1) problems.push("страница перезагрузилась при смене языка");
    if (page.url() !== url) problems.push(`адрес изменился: ${page.url()}`);
    if ((await page.evaluate(() => localStorage.getItem("td.locale"))) !== other) problems.push("выбор языка не сохранён в localStorage");
    problems.push(...(await pageProblems(page, other)));
    await switchTo(lang);
    if ((await page.evaluate(() => localStorage.getItem("td.locale"))) !== lang) problems.push("возврат языка не сохранён");
  });

  await step("меню пользователя и выход", async () => {
    await page.locator('button[aria-haspopup="menu"]').last().click();
    await page.getByRole("menuitem", { name: L.logout }).click();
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
    console.log(`\n${who.role} (${PASSWORD ? who.login : "быстрый вход"}), десктоп и 390, языки: ${LANGS.join(", ")}`);
    const from = results.length;
    for (const lang of LANGS) {
      await runRole(browser, who, false, lang);
      await runRole(browser, who, true, lang);
    }
    let shown = "";
    for (const r of results.slice(from)) {
      if (r.role !== shown) console.log(`  — ${(shown = r.role)}`);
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
