import { BrowserRouter, Route, Routes } from "react-router";
import { AssignmentsPage } from "./assignments/AssignmentsPage";
import { MyAssignmentsPage } from "./assignments/MyAssignmentsPage";
import { AuthProvider } from "./auth/AuthContext";
import { HomeRedirect, RequireAuth, RequireRole, SessionGate } from "./auth/guards";
import { LoginPage } from "./auth/LoginPage";
import { sections } from "./auth/roles";
import { DashboardPage } from "./dashboard/DashboardPage";
import { ProjectsPage } from "./projects/ProjectsPage";
import { AppLayout } from "./shared/layout/AppLayout";
import { ErrorBoundary } from "./shared/ui/ErrorBoundary";

const pages = [
  { ...sections.dashboard, element: <DashboardPage /> },
  { ...sections.assignments, element: <AssignmentsPage /> },
  { ...sections.projects, element: <ProjectsPage /> },
  { ...sections.myAssignments, element: <MyAssignmentsPage /> },
];

export function App() {
  return (
    <ErrorBoundary>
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
                {pages.map((p) => (
                  <Route key={p.path} path={p.path} element={<RequireRole roles={p.roles}>{p.element}</RequireRole>} />
                ))}
                <Route path="*" element={<HomeRedirect />} />
              </Route>
            </Routes>
          </SessionGate>
        </AuthProvider>
      </BrowserRouter>
    </ErrorBoundary>
  );
}
