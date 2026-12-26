import { Link } from "react-router";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { Page } from "../shared/layout/Page";
import { Count } from "../shared/ui/Count";
import { DataTable, type Column } from "../shared/ui/DataTable";
import { Loaded } from "../shared/ui/Loaded";
import { EmptyState } from "../shared/ui/State";
import type { DepartmentStats } from "./types";
import "./departments.css";

// Клик по отделу открывает «Поручения», отфильтрованные по нему (параметр dept, см. useListParams).
const listPath = (d: DepartmentStats) => `/assignments?dept=${encodeURIComponent(d.name)}`;

const num = (value: number, className?: string) => (
  <span className={value === 0 ? "dept-zero" : className}>
    <Count value={value} />
  </span>
);

const LEGEND = [
  ["work", "departments.inWork"],
  ["review", "departments.inReview"],
  ["overdue", "departments.overdue"],
  ["done", "departments.done"],
] as const;

/** Полоса загрузки: сегменты как на дашборде; весь трек — самый загруженный отдел, поэтому длины сравнимы. */
function LoadBar({ d, max }: { d: DepartmentStats; max: number }) {
  if (d.total === 0) return <span className="muted">{t("departments.loadEmpty")}</span>;
  const label = t("departments.loadLabel", {
    total: d.total,
    inWork: d.inWork,
    inReview: d.inReview,
    overdue: d.overdue,
    done: d.done,
  });
  const segments = [
    ["work", d.inWork],
    ["review", d.inReview],
    ["overdue", d.overdue],
    ["done", d.done],
  ] as const;
  return (
    <span className="load" title={label}>
      <span className="load-track" role="img" aria-label={label}>
        <span className="load-fill" style={{ width: `${(d.total / max) * 100}%` }}>
          {segments.map(([kind, n]) =>
            n > 0 ? <span key={kind} className={`load-${kind}`} style={{ flexGrow: n }} /> : null,
          )}
        </span>
      </span>
    </span>
  );
}

function columns(max: number): Column<DepartmentStats>[] {
  return [
    {
      key: "name",
      header: t("departments.name"),
      label: null,
      className: "col-title",
      cell: (d) => (
        <Link className="cell-title" to={listPath(d)} title={t("departments.open")}>
          {d.name}
        </Link>
      ),
    },
    {
      key: "head",
      header: t("departments.head"),
      className: "col-head",
      cell: (d) => d.head || <span className="muted">{t("departments.noHead")}</span>,
    },
    { key: "inWork", header: t("departments.inWork"), className: "col-count col-tight", cell: (d) => num(d.inWork) },
    { key: "inReview", header: t("departments.inReview"), className: "col-count col-tight", cell: (d) => num(d.inReview) },
    { key: "overdue", header: t("departments.overdue"), className: "col-count col-tight", cell: (d) => num(d.overdue, "dept-overdue") },
    { key: "done", header: t("departments.done"), className: "col-count col-tight", cell: (d) => num(d.done) },
    { key: "total", header: t("departments.total"), className: "col-count col-tight", cell: (d) => num(d.total) },
    { key: "load", header: t("departments.load"), className: "col-load", cell: (d) => <LoadBar d={d} max={max} /> },
  ];
}

// Отделы для начальника Службы и помощника: нагрузка по сегментам дашборда. Только чтение.
export function DepartmentsPage() {
  const list = useApi<{ items: DepartmentStats[] }>("/api/departments");
  return (
    <Page title={t("departments.title")} subtitle={t("departments.subtitle")}>
      {/* цвета полосы «Загрузка» названы словами: цвет не единственный носитель смысла */}
      <ul className="load-legend" aria-label={t("departments.legend")}>
        {LEGEND.map(([kind, key]) => (
          <li key={kind}>
            <span className={`load-swatch load-${kind}`} aria-hidden="true" />
            {t(key)}
          </li>
        ))}
      </ul>
      <Loaded query={list}>
        {({ items }) => (
          <DataTable
            label={t("departments.tableLabel")}
            rows={items}
            rowKey={(d) => d.id}
            rowHref={listPath}
            empty={<EmptyState inline title={t("emptyState.departments.title")} hint={t("emptyState.departments.hint")} />}
            columns={columns(Math.max(...items.map((d) => d.total), 1))}
          />
        )}
      </Loaded>
    </Page>
  );
}
