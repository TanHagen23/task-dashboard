import { useState, type ReactNode } from "react";
import { Link, useSearchParams } from "react-router";
import { t } from "../i18n";
import { useToast } from "../shared/toast/useToast";
import { Count } from "../shared/ui/Count";
import type { Column } from "../shared/ui/DataTable";
import { Icon, type IconName } from "../shared/ui/Icon";
import { acceptAssignment, archiveAssignment, unarchiveAssignment } from "./api";
import { deadlineNote } from "./AssignmentTable";
import { DueDate } from "./DueDate";
import { StatusBadge } from "./StatusBadge";
import type { AssignmentListItem } from "./types";
import "./assignments.css";

// Списки «Поручения» и «Мои поручения»: колонки, иконки действий и фильтры.

export type ListTab = "all" | "review" | "archive";

/** Вкладка, поиск и отдел живут в адресе: после карточки «назад» возвращает к тому же виду. */
export function useListParams(tabs: readonly ListTab[]) {
  const [params, setParams] = useSearchParams();
  const raw = params.get("tab") ?? "all";
  const tab: ListTab = tabs.includes(raw as ListTab) ? (raw as ListTab) : "all";
  const set = (key: string, value: string) =>
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (value) next.set(key, value);
        else next.delete(key);
        return next;
      },
      // ввод в поиске не плодит записи в истории браузера, смена вкладки — да
      { replace: key !== "tab" },
    );
  return {
    tab,
    query: params.get("q") ?? "",
    department: params.get("dept") ?? "",
    project: params.get("project") ?? "",
    setTab: (v: string) => set("tab", v === "all" ? "" : v),
    setQuery: (v: string) => set("q", v),
    setDepartment: (v: string) => set("dept", v),
    setProject: (v: string) => set("project", v),
    /** Сбросить поиск, отдел и проект одним изменением адреса (вкладка остаётся). */
    reset: () =>
      setParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          next.delete("q");
          next.delete("dept");
          next.delete("project");
          return next;
        },
        { replace: true },
      ),
  };
}

const normalize = (s: string) => s.toLocaleLowerCase("ru").replaceAll("ё", "е").trim();

/** Поиск по номеру и сути, фильтры по отделу и проекту. Работают вместе с вкладкой. */
export function matches(a: AssignmentListItem, query: string, department: string, project = ""): boolean {
  if (department && a.department !== department) return false;
  if (project && a.project !== project) return false;
  const q = normalize(query);
  return !q || normalize(a.number).includes(q) || normalize(a.title).includes(q);
}

const distinct = (values: string[]) => [...new Set(values)].filter(Boolean).sort((a, b) => a.localeCompare(b, "ru"));

export function departmentsOf(lists: AssignmentListItem[][]): string[] {
  return distinct(lists.flat().map((a) => a.department));
}

export function projectsOf(lists: AssignmentListItem[][]): string[] {
  return distinct(lists.flat().map((a) => a.project ?? ""));
}

/** Колонки таблицы поручений. department: колонка «Отдел» (у исполнителя он один, колонки нет). */
export function assignmentColumns({
  detailPath,
  department,
  evidence,
  actions,
}: {
  detailPath: (id: number) => string;
  department: boolean;
  /** Начало текста-доказательства под сутью (вкладка «На проверке»). */
  evidence: boolean;
  actions: (a: AssignmentListItem) => ReactNode;
}): Column<AssignmentListItem>[] {
  const columns: (Column<AssignmentListItem> | false)[] = [
    { key: "number", header: t("assignment.number"), label: null, className: "col-number", cell: (a) => a.number },
    {
      key: "title",
      header: t("assignment.title"),
      label: null,
      className: "col-title",
      cell: (a) => (
        <>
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
    department && {
      key: "department",
      header: t("assignment.department"),
      className: "col-department",
      // ответственный (начальник отдела) однозначно следует из отдела: имя — в подсказке, строка ниже
      cell: (a) => (
        <span className="cell-department" title={`${a.department} · ${a.assignee}`}>
          {a.department}
        </span>
      ),
    },
    { key: "status", header: t("assignment.status"), className: "col-fit", cell: (a) => <StatusBadge assignment={a} /> },
    {
      key: "due",
      header: t("assignment.due"),
      className: "col-fit",
      cell: (a) => <DueDate a={a} note={deadlineNote(a)} />,
    },
    {
      key: "progress",
      header: t("assignment.progress"),
      className: "col-progress",
      cell: (a) => (
        <div className="progress">
          <progress max={100} value={a.progress} aria-label={t("assignment.progress")} />
          <span>
            <Count value={a.progress} />%
          </span>
        </div>
      ),
    },
    { key: "actions", header: t("rowAction.column"), label: null, className: "col-actions", cell: actions },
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
