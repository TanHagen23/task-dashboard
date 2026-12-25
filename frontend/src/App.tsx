import { BrowserRouter, Route, Routes } from "react-router";
import { AssignmentDetailPage } from "./assignments/AssignmentDetailPage";
import { AssignmentsPage } from "./assignments/AssignmentsPage";
import { MyAssignmentsPage } from "./assignments/MyAssignmentsPage";
import { AuthProvider } from "./auth/AuthContext";
import {
  HomeRedirect,
  RequireAuth,
  RequireRole,
  SessionGate,
} from "./auth/guards";
import { LoginPage } from "./auth/LoginPage";
import { sections } from "./auth/roles";
import { DashboardPage } from "./dashboard/DashboardPage";
import { DepartmentsPage } from "./departments/DepartmentsPage";
import { JournalPage } from "./journal/JournalPage";
import { ProjectDetailPage } from "./projects/ProjectDetailPage";
import { ProjectsPage } from "./projects/ProjectsPage";
import { AppLayout } from "./shared/layout/AppLayout";
import { NotFoundPage } from "./shared/layout/NotFoundPage";
import { ToastProvider } from "./shared/toast/ToastProvider";
import { ErrorBoundary } from "./shared/ui/ErrorBoundary";

const pages = [
  { ...sections.dashboard, element: <DashboardPage /> },
  { ...sections.assignments, element: <AssignmentsPage /> },
  { ...sections.projects, element: <ProjectsPage /> },
  { ...sections.departments, element: <DepartmentsPage /> },
  { ...sections.journal, element: <JournalPage /> },
  { ...sections.myAssignments, element: <MyAssignmentsPage /> },
];

// Страницы без пункта меню: карточки поручения и проекта. Роль проверяет и сервер.
// «Новое поручение» — окно на странице «Поручения», отдельной страницы нет.
const subPages = [
  {
    path: "/assignments/:id",
    roles: ["chief", "assistant"] as const,
    element: <AssignmentDetailPage />,
  },
  {
    path: "/my/:id",
    roles: ["executor"] as const,
    element: <AssignmentDetailPage />,
  },
  {
    path: "/projects/:id",
    roles: ["chief", "assistant"] as const,
    element: <ProjectDetailPage />,
  },
];

export function App() {
  return (
    <ErrorBoundary>
      {/* выше роутера: тост остаётся при переходе на другую страницу */}
      <ToastProvider>
        <BrowserRouter>
          <AuthProvider>
            <SessionGate>
              <Routes>
                <Route path="/login" element={<LoginPage />} />
                <Route
                  element={
                    <RequireAuth>
                      <AppLayout />
                    </RequireAuth>
                  }
                >
                  {[...pages, ...subPages].map((p) => (
                    <Route
                      key={p.path}
                      path={p.path}
                      element={
                        <RequireRole roles={p.roles}>{p.element}</RequireRole>
                      }
                    />
                  ))}
                  <Route path="/" element={<HomeRedirect />} />
                </Route>
                <Route path="*" element={<NotFoundPage />} />
              </Routes>
            </SessionGate>
          </AuthProvider>
        </BrowserRouter>
      </ToastProvider>
    </ErrorBoundary>
  );
}
