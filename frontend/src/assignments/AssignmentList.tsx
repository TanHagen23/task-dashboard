import { useEffect, useState, type ReactNode } from "react";
import { Link } from "react-router";
import { t } from "../i18n";
import { putParam, useQueryParams } from "../shared/router/useQueryParams";
import { useToast } from "../shared/toast/useToast";
import { formatDate } from "../shared/format";
import { Count } from "../shared/ui/Count";
import type { Column } from "../shared/ui/DataTable";
import { Icon, type IconName } from "../shared/ui/Icon";
import type { ToolbarDate, ToolbarFilter } from "../shared/ui/FilterBar";
import { acceptAssignment, archiveAssignment, unarchiveAssignment } from "./api";
import { deadlineNote } from "./AssignmentTable";
import { DueDate } from "./DueDate";
import { StatusBadge } from "./StatusBadge";
import { STATUS_FILTER_VALUES, type AssignmentListItem } from "./types";
import "./assignments.css";

// Списки «Поручения» и «Мои поручения»: колонки, иконки действий и фильтры.

export type ListTab = "all" | "review" | "archive";

const SEARCH_DELAY_MS = 300;

/** Параметры адреса, которые уходят на сервер как фильтр (порядок постоянный: тот же вид — тот же запрос). */
/** Календарный день ГГГГ-ММ-ДД, существующий в календаре, иначе пусто. */
const validDay = (v: string | null): string => {
  if (!v || !/^\d{4}-\d{2}-\d{2}$/.test(v)) return "";
  const d = new Date(`${v}T00:00:00Z`);
  return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === v ? v : "";
};

const FILTER_KEYS = ["q", "status", "assignee", "dept", "project", "from", "to"] as const;

/**
 * Вкладка, поиск и фильтры (статус, ответственный, отдел, проект, срок с … по …) живут в адресе
 * (?tab=&q=&status=&assignee=&dept=&project=&from=&to=): после карточки «назад» возвращает к тому же виду.
 * Фильтрует сервер: query — готовая строка запроса для GET /api/assignments (и /archive, /api/my/assignments).
 * Вкладка в запрос не входит: это вид одного списка, она работает вместе с фильтрами.
 * Поиск обновляет адрес с задержкой, пока человек печатает, запросы не уходят.
 */
export function useListParams(tabs: readonly ListTab[]) {
  const { params, update } = useQueryParams();
  const raw = params.get("tab") ?? "all";
  const tab: ListTab = tabs.includes(raw as ListTab) ? (raw as ListTab) : "all";
  const urlQuery = params.get("q") ?? "";
  const [typed, setTyped] = useState(urlQuery);

  // ввод в поиске и фильтры не плодят записи в истории браузера, смена вкладки — да
  const set = (key: string, value: string) => update((next) => putParam(next, key, value), key !== "tab");

  // адрес изменили снаружи («Сбросить», кнопка «назад»): поле поиска показывает то же
  useEffect(() => setTyped(urlQuery), [urlQuery]);
  useEffect(() => {
    if (typed.trim() === urlQuery) return;
    const timer = window.setTimeout(() => set("q", typed.trim()), SEARCH_DELAY_MS);
    return () => window.clearTimeout(timer);
    // set собирается заново на каждый рендер, а нужен только текст поиска
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [typed, urlQuery]);

  // Адрес могут набрать руками: то, что сервер не примет (чужой статус, не дата, не число), считается пустым,
  // иначе вместо списка была бы ошибка 422.
  const from = validDay(params.get("from"));
  const to = validDay(params.get("to"));
  const filters = {
    query: urlQuery,
    status: (STATUS_FILTER_VALUES as readonly string[]).includes(params.get("status") ?? "") ? params.get("status")! : "",
    assignee: /^[1-9]\d{0,9}$/.test(params.get("assignee") ?? "") ? params.get("assignee")! : "",
    department: params.get("dept") ?? "",
    project: params.get("project") ?? "",
    from: from && to && from > to ? "" : from,
    to,
  };
  const query = new URLSearchParams(
    Object.entries({ q: filters.query, status: filters.status, assignee: filters.assignee, dept: filters.department, project: filters.project, from: filters.from, to: filters.to }).filter(
      ([, v]) => v,
    ),
  ).toString();

  return {
    tab,
    ...filters,
    typed,
    query,
    /** Задано хоть одно условие: поиск, статус, ответственный, отдел, проект или срок. */
    filtered: query !== "",
    setTyped,
    setTab: (v: string) => set("tab", v === "all" ? "" : v),
    setStatus: (v: string) => set("status", v),
    setAssignee: (v: string) => set("assignee", v),
    setDepartment: (v: string) => set("dept", v),
    setProject: (v: string) => set("project", v),
    setFrom: (v: string) => set("from", v),
    setTo: (v: string) => set("to", v),
    /** Сбросить поиск и все фильтры одним изменением адреса (вкладка остаётся). */
    reset: () => {
      setTyped("");
      update((next) => {
        for (const k of FILTER_KEYS) next.delete(k);
      }, true);
    },
  };
}

/** «?строка» к адресу API или пусто. */
export const withQuery = (path: string, query: string) => (query ? `${path}?${query}` : path);

/** Пункты фильтра: «все» и значения; выбранное из адреса остаётся в списке, даже если сервер его не назвал. */
export function optionsWith(all: string, values: { value: string; label: string }[], current: string) {
  const list = [{ value: "", label: all }, ...values];
  return current && !list.some((o) => o.value === current) ? [...list, { value: current, label: current }] : list;
}

/** Фильтр «Статус»: четыре хранимых статуса и «Просрочено» (срок прошёл, не исполнено; считает сервер). */
export const statusFilter = (view: { status: string; setStatus: (v: string) => void }): ToolbarFilter => ({
  id: "status",
  label: t("list.statusFilter"),
  value: view.status,
  options: optionsWith(
    t("list.allStatuses"),
    STATUS_FILTER_VALUES.map((s) => ({ value: s, label: t(`status.${s}`) })),
    view.status,
  ),
  onChange: view.setStatus,
});

/** Поля «Срок с … по …». Одна дата не может быть позже другой. */
export const periodDates = (view: { from: string; to: string; setFrom: (v: string) => void; setTo: (v: string) => void }): ToolbarDate[] => [
  { id: "from", label: t("list.dueFrom"), value: view.from, max: view.to || undefined, onChange: view.setFrom },
  { id: "to", label: t("list.dueTo"), value: view.to, min: view.from || undefined, onChange: view.setTo },
];

/**
 * Колонки таблицы поручений. who — какие колонки о людях:
 * «full» (начальник и помощник): «Ответственный» (имя, ниже отдел мелко) и «Кто дал» (имя, ниже дата поручения);
 * «assignee» (поручения проекта, страница уже): только «Ответственный»;
 * «mine» (исполнитель): «Кто дал · дата поручения» (ответственный и отдел у него один, колонки нет).
 */
export function assignmentColumns({
  detailPath,
  who,
  evidence,
  actions,
}: {
  detailPath: (id: number) => string;
  who: "full" | "assignee" | "mine";
  /** Начало текста-доказательства под сутью (вкладка «На проверке»). */
  evidence: boolean;
  actions: (a: AssignmentListItem) => ReactNode;
}): Column<AssignmentListItem>[] {
  // в «full» колонок больше всего: поля у ячеек плотнее, иначе на 1280 таблица уходит в прокрутку
  const tight = who === "full" ? " col-tight" : "";
  const columns: (Column<AssignmentListItem> | false)[] = [
    // в «full» номер стоит мелко над сутью (как на дашборде): отдельная колонка не оставляла места людям и датам
    who !== "full" && { key: "number", header: t("assignment.number"), label: null, className: "col-number", cell: (a) => a.number },
    {
      key: "title",
      header: t("assignment.title"),
      label: null,
      className: "col-title",
      cell: (a) => (
        <>
          {who === "full" && <small className="cell-number">{a.number}</small>}
          <Link className="cell-title" to={detailPath(a.id)}>
            {a.title}
          </Link>
          {evidence && a.evidence && (
            <p className="evidence-quote">
              <span>{t("assignment.reviewEvidence")}:</span> {a.evidence}
            </p>
          )}
        </>
      ),
    },
    who !== "mine" && {
      key: "assignee",
      header: t("assignment.assignee"),
      className: `col-assignee${tight}`,
      // имя ответственного (начальника отдела), под ним отдел мелко; в подсказке то же целиком
      cell: (a) => (
        <span className="cell-stack" title={`${a.assignee} · ${a.department}`}>
          <span className="cell-person">{a.assignee}</span>
          <small className="cell-department">{a.department}</small>
        </span>
      ),
    },
    who !== "assignee" && {
      key: "givenBy",
      header: t("assignment.givenByOn"),
      label: t("assignment.givenBy"),
      className: `col-given${tight}`,
      // кто дал, под ним дата поручения мелко
      cell: (a) => (
        <span className="cell-stack" title={`${a.givenBy} · ${formatDate(a.givenOn)}`}>
          <span className="cell-person">{a.givenBy}</span>
          <small>{formatDate(a.givenOn)}</small>
        </span>
      ),
    },
    { key: "status", header: t("assignment.status"), className: `col-fit${tight}`, cell: (a) => <StatusBadge assignment={a} /> },
    {
      key: "due",
      header: t("assignment.due"),
      className: `col-fit${tight}`,
      cell: (a) => <DueDate a={a} note={deadlineNote(a)} />,
    },
    {
      key: "progress",
      header: t("assignment.progress"),
      className: `col-progress${tight}`,
      cell: (a) => (
        <div className="progress">
          <progress max={100} value={a.progress} aria-label={t("assignment.progress")} role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={a.progress} />
          <span>
            <Count value={a.progress} />%
          </span>
        </div>
      ),
    },
    { key: "actions", header: t("rowAction.column"), label: null, className: `col-actions${tight}`, cell: actions },
  ];
  return columns.filter((c): c is Column<AssignmentListItem> => Boolean(c));
}

/**
 * Иконки действий в строке. Показываются по allowed от сервера (сервер проверит действие заново).
 * «Открыть» есть всегда; «Перенести срок» открывает окно (onPostpone); остальное — сразу, без окна:
 * «Принято» и архив обратимы или безопасны, отклик — тост.
 */
export function RowActions({
  a,
  detailPath,
  onPostpone,
  onChanged,
}: {
  a: AssignmentListItem;
  detailPath: (id: number) => string;
  onPostpone?: (a: AssignmentListItem) => void;
  onChanged: () => void;
}) {
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const may = (c: AssignmentListItem["allowed"][number]) => a.allowed.includes(c);
  const label = (action: string) => t("rowAction.label", { action, number: a.number });

  async function run(send: (id: number) => Promise<void>, success: string) {
    setBusy(true);
    try {
      await send(a.id);
      toast.success(success);
    } catch {
      // текст ошибки тостом показывает слой запросов
    } finally {
      setBusy(false);
      onChanged(); // и после отказа: статус мог измениться у другого пользователя
    }
  }

  const button = (icon: IconName, title: string, onClick: () => void, extra?: { className?: string; dialog?: boolean }) => (
    <button
      type="button"
      className={["icon-button", extra?.className].filter(Boolean).join(" ")}
      title={title}
      aria-label={label(title)}
      aria-haspopup={extra?.dialog ? "dialog" : undefined}
      disabled={busy}
      onClick={onClick}
    >
      <Icon name={icon} />
    </button>
  );

  return (
    <span className="row-actions">
      <Link className="icon-button" to={detailPath(a.id)} title={t("rowAction.open")} aria-label={label(t("rowAction.open"))}>
        <Icon name="eye" />
      </Link>
      {may("accept") &&
        button("check", t("rowAction.accept"), () => void run(acceptAssignment, t("toast.accepted")), {
          className: "row-action-accent",
        })}
      {may("postpone") && onPostpone && button("calendar", t("rowAction.postpone"), () => onPostpone(a), { dialog: true })}
      {may("archive") &&
        button("archive", t("rowAction.archive"), () => void run(archiveAssignment, t("toast.archived", { number: a.number })))}
      {may("unarchive") &&
        button("unarchive", t("rowAction.unarchive"), () => void run(unarchiveAssignment, t("toast.unarchived", { number: a.number })), {
          className: "row-action-accent",
        })}
    </span>
  );
}
