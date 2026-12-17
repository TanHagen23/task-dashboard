import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { ApiError, setUnauthenticatedHandler } from "../shared/api/http";
import { fetchMe, postDevLogin, postLogin, postLogout, type User } from "./api";
import type { Role } from "./roles";

type AuthState =
  | { status: "loading" }
  | { status: "unavailable" }
  | { status: "anonymous" }
  | { status: "authenticated"; user: User };

interface Auth {
  state: AuthState;
  login: (login: string, password: string) => Promise<void>;
  devLogin: (role: Role) => Promise<void>;
  logout: () => Promise<void>;
  reload: () => void;
}

const AuthContext = createContext<Auth | null>(null);

const isUnauthenticated = (err: unknown) => err instanceof ApiError && err.status === 401;

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({ status: "loading" });

  const reload = useCallback(() => {
    fetchMe()
      .then((user) => setState({ status: "authenticated", user }))
      .catch((err) => setState({ status: isUnauthenticated(err) ? "anonymous" : "unavailable" }));
  }, []);

  useEffect(() => {
    setUnauthenticatedHandler(() => setState({ status: "anonymous" }));
    reload();
  }, [reload]);

  // Cookie общая для вкладок одного окна: вернувшись во вкладку, перечитываем, кто вошёл.
  useEffect(() => {
    const onFocus = () => {
      fetchMe()
        .then((user) => setState({ status: "authenticated", user }))
        .catch((err) => {
          if (isUnauthenticated(err)) setState({ status: "anonymous" });
        });
    };
    window.addEventListener("focus", onFocus);
    return () => window.removeEventListener("focus", onFocus);
  }, []);

  const auth = useMemo<Auth>(
    () => ({
      state,
      reload,
      login: async (login, password) => {
        const user = await postLogin(login, password);
        setState({ status: "authenticated", user });
      },
      devLogin: async (role) => {
        const user = await postDevLogin(role);
        setState({ status: "authenticated", user });
      },
      logout: async () => {
        try {
          await postLogout();
          setState({ status: "anonymous" });
        } catch (err) {
          // cookie httpOnly стереть из JS нельзя, поэтому не делаем вид, что вышли
          console.error(err);
          setState({ status: "unavailable" });
        }
      },
    }),
    [state, reload],
  );

  return <AuthContext.Provider value={auth}>{children}</AuthContext.Provider>;
}

export function useAuth(): Auth {
  const auth = useContext(AuthContext);
  if (!auth) throw new Error("useAuth вне AuthProvider");
  return auth;
}

/** Для экранов за RequireAuth, где пользователь точно есть. */
export function useUser(): User {
  const { state } = useAuth();
  if (state.status !== "authenticated") throw new Error("useUser без входа");
  return state.user;
}
