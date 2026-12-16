import { useEffect, useState } from "react";
import { fetchHealth, type Health } from "./api/health";
import { t } from "./i18n";

type HealthState =
  | { kind: "checking" }
  | { kind: "unavailable" }
  | { kind: "loaded"; health: Health };

function useHealth(): HealthState {
  const [state, setState] = useState<HealthState>({ kind: "checking" });
  useEffect(() => {
    const ctrl = new AbortController();
    fetchHealth(ctrl.signal)
      .then((health) => setState({ kind: "loaded", health }))
      .catch((err) => {
        if (!ctrl.signal.aborted) {
          console.error(err);
          setState({ kind: "unavailable" });
        }
      });
    return () => ctrl.abort();
  }, []);
  return state;
}

function Row({
  label,
  value,
  tone,
}: {
  label: string;
  value: string;
  tone: "ok" | "bad" | "muted";
}) {
  return (
    <div className="row">
      <dt>{label}</dt>
      <dd className={`pill pill-${tone}`}>{value}</dd>
    </div>
  );
}

function SystemStatus() {
  const state = useHealth();

  let rows: React.ReactNode;
  if (state.kind === "checking") {
    rows = (
      <Row
        label={t("system.server")}
        value={t("system.checking")}
        tone="muted"
      />
    );
  } else if (state.kind === "unavailable") {
    rows = (
      <Row
        label={t("system.server")}
        value={t("system.unavailable")}
        tone="bad"
      />
    );
  } else {
    const { health } = state;
    rows = (
      <>
        <Row label={t("system.server")} value={t("system.ok")} tone="ok" />
        <Row
          label={t("system.database")}
          value={health.db === "ok" ? t("system.ok") : t("system.error")}
          tone={health.db === "ok" ? "ok" : "bad"}
        />
        {health.migration && (
          <Row
            label={t("system.schema")}
            value={health.migration}
            tone="muted"
          />
        )}
      </>
    );
  }

  return (
    <section
      className="card"
      aria-labelledby="system-title"
      data-testid="system-status"
    >
      <h2 id="system-title">{t("system.title")}</h2>
      <dl>{rows}</dl>
    </section>
  );
}

export function App() {
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <h1>{t("app.title")}</h1>
          <p className="subtitle">{t("app.org")}</p>
        </div>
        <span className="badge">{t("app.sampleBadge")}</span>
      </header>
      <SystemStatus />
      <p className="note">{t("app.underConstruction")}</p>
    </main>
  );
}
