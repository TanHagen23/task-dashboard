import type { ReactNode } from "react";
import { Link } from "react-router";
import { useUser } from "../auth/AuthContext";
import type { Role } from "../auth/roles";
import { t } from "../i18n";
import { useApi } from "../shared/api/useApi";
import { formatDate } from "../shared/format";
import { Page } from "../shared/layout/Page";
import { putParam, useQueryParams } from "../shared/router/useQueryParams";
import { DataTable, type Column } from "../shared/ui/DataTable";
import { FilterBar } from "../shared/ui/FilterBar";
import { Loaded } from "../shared/ui/Loaded";
import { EmptyState, NoMatchState } from "../shared/ui/State";
import { ActiveBadge, RoleBadge, UserAvatar } from "./parts";
import { UserRowActions } from "./RowActions";
import { USER_ROLES, type UserList, type UserRow } from "./types";
import { UserDialogs } from "./UserDialogs";
import { useUserActions } from "./useUserActions";
import "./users.css";

const detailPath = (u: UserRow) => `/users/${u.id}`;

const normalize = (s: string) => s.toLocaleLowerCase("ru").replaceAll("ё", "е").trim();

/** Поиск по ФИО или логину и фильтр по роли работают вместе; весь список приходит целиком. */
function matches(u: UserRow, query: string, role: string): boolean {
  if (role && u.role !== role) return false;
  const q = normalize(query);
  return !q || normalize(u.fullName).includes(q) || normalize(u.login).includes(q);
}

/** Поиск и роль живут в адресе (?q=&role=): после страницы пользователя «назад» возвращает к тому же виду. */
function useUserParams() {
  const { params, update } = useQueryParams();
  const raw = params.get("role") ?? "";
  const role: Role | "" = (USER_ROLES as readonly string[]).includes(raw) ? (raw as Role) : "";
  const set = (key: string, value: string) => update((next) => putParam(next, key, value), true);
  return {
    query: params.get("q") ?? "",
    role,
    setQuery: (v: string) => set("q", v),
    setRole: (v: string) => set("role", v),
    reset: () =>
      update((next) => {
        for (const k of [...next.keys()]) next.delete(k);
      }, true),
  };
}

function columns(actions: (u: UserRow) => ReactNode): Column<UserRow>[] {
  return [
    {
      key: "user",
      header: t("users.user"),
      label: null,
      className: "col-user",
      cell: (u) => (
        <span className="user-cell">
          <UserAvatar fullName={u.fullName} />
          <Link className="cell-title" to={detailPath(u)}>
            {u.fullName}
          </Link>
        </span>
      ),
    },
    { key: "login", header: t("users.login"), className: "col-fit", cell: (u) => <span className="user-login">{u.login}</span> },
    { key: "role", header: t("users.role"), className: "col-fit", cell: (u) => <RoleBadge role={u.role} /> },
    {
      key: "department",
      header: t("users.department"),
      className: "col-department",
      // не длиннее двух строк (как отдел в списке поручений), полное название — в подсказке
      cell: (u) =>
        u.department ? (
          <span className="cell-department" title={u.department}>
            {u.department}
          </span>
        ) : (
          <span className="muted">—</span>
        ),
    },
    { key: "createdAt", header: t("users.createdAt"), className: "col-fit", cell: (u) => formatDate(u.createdAt.slice(0, 10)) },
    { key: "status", header: t("users.status"), className: "col-fit", cell: (u) => <ActiveBadge active={u.active} /> },
    { key: "actions", header: t("rowAction.column"), label: null, className: "col-actions", cell: actions },
  ];
}

// «Пользователи и роли»: учётными записями управляет только администратор. Сервер проверяет роль заново,
// иконки строки берутся из allowed. Пароль нигде не показывается и не приходит в списке.
export function UsersPage() {
  const me = useUser();
  const list = useApi<UserList>("/api/users");
  const view = useUserParams();
  const actions = useUserActions(list.reload);
  const data = list.status === "ready" ? list.data : null;

  const addButton = data?.allowed.includes("user_create") ? (
    <button type="button" className="button button-primary" aria-haspopup="dialog" onClick={() => actions.open("create")}>
      {t("users.add")}
    </button>
  ) : undefined;

  return (
    <Page title={t("users.title")} subtitle={t("users.subtitle")} actions={addButton}>
      <Loaded query={list}>
        {({ items }) => {
          const rows = items.filter((u) => matches(u, view.query, view.role));
          const filtered = Boolean(view.query || view.role);
          return (
            <>
              <FilterBar
                search={view.query}
                onSearch={view.setQuery}
                searchPlaceholder={t("users.searchPlaceholder")}
                filters={[
                  {
                    id: "role",
                    label: t("users.roleFilter"),
                    value: view.role,
                    options: [
                      { value: "", label: t("users.allRoles") },
                      ...USER_ROLES.map((r) => ({ value: r, label: t(`users.roleName.${r}`) })),
                    ],
                    onChange: view.setRole,
                  },
                ]}
                onReset={view.reset}
                canReset={filtered}
              />
              <DataTable
                label={t("users.tableLabel")}
                rows={rows}
                rowKey={(u) => u.id}
                rowHref={detailPath}
                empty={
                  filtered ? (
                    <NoMatchState onReset={view.reset} />
                  ) : (
                    <EmptyState inline title={t("emptyState.users.title")} hint={t("emptyState.users.hint")} action={addButton} />
                  )
                }
                columns={columns((u) => (
                  <UserRowActions
                    user={u}
                    onEdit={() => actions.open("edit", u)}
                    onPassword={() => actions.open("password", u)}
                    onDisable={() => actions.open("disable", u)}
                    onEnable={() => void actions.enable(u)}
                  />
                ))}
              />
            </>
          );
        }}
      </Loaded>
      <UserDialogs
        dialog={actions.dialog}
        departments={data?.departments ?? []}
        selfId={me.id}
        onClose={actions.close}
        onChanged={list.reload}
      />
    </Page>
  );
}
