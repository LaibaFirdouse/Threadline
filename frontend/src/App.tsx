import { useCallback, useEffect, useState } from "react";
import { Link2, Loader2, Server } from "lucide-react";
import { isBackendReachable, resolveApiBaseUrl } from "./api/client";
import ImportPage from "./pages/ImportPage";
import AnalyzePage from "./pages/AnalyzePage";
import ContextPage from "./pages/ContextPage";
import type { Repository, ThreadlineSession } from "./types";

export type AppRoute =
  | { name: "import" }
  | {
      name: "analyze";
      sessionId: string;
      project: Repository;
      sourceSessionIds: string[];
      onDone: (session: ThreadlineSession) => void;
    }
  | {
      name: "context";
      sessionId: string;
      project: Repository;
      sourceSessionIds: string[];
      initialSession: ThreadlineSession | null;
    };

type BackendState = "checking" | "online" | "offline";

function BackendIndicator({ state }: { state: BackendState }) {
  return (
    <div
      className="flex items-center gap-2 text-xs"
      title={`Backend: ${resolveApiBaseUrl()}`}
    >
      {state === "checking" ? (
        <Loader2 className="h-3.5 w-3.5 animate-spin text-fg-faint" />
      ) : state === "online" ? (
        <span className="h-2 w-2 rounded-full bg-ok tl-pulse-dot" />
      ) : (
        <span className="h-2 w-2 rounded-full bg-danger" />
      )}
      <span className={state === "offline" ? "text-danger" : "text-fg-muted"}>
        {state === "checking"
          ? "Backend…"
          : state === "online"
            ? "Backend online"
            : "Backend offline"}
      </span>
    </div>
  );
}

/**
 * App root: owns the Import -> Analyze -> Context flow and the shared chrome
 * (header with backend status).
 */
export default function App() {
  const [route, setRoute] = useState<AppRoute>({ name: "import" });
  const [backend, setBackend] = useState<BackendState>("checking");

  const probe = useCallback(() => {
    let stale = false;
    setBackend((s) => (s === "offline" ? s : "checking"));
    void isBackendReachable().then((ok) => {
      if (!stale) setBackend(ok ? "online" : "offline");
    });
    return () => {
      stale = true;
    };
  }, []);

  useEffect(() => {
    probe();
    const timer = setInterval(probe, 15000);
    return () => clearInterval(timer);
  }, [probe]);

  const startAnalysis = (sessionId: string, project: Repository, sourceSessionIds: string[]) => {
    setRoute({
      name: "analyze",
      sessionId,
      project,
      sourceSessionIds,
      onDone: (session) =>
        setRoute({
          name: "context",
          sessionId,
          project,
          sourceSessionIds,
          initialSession: session,
        }),
    });
  };

  return (
    <div className="flex min-h-full flex-col">
      <header className="sticky top-0 z-40 border-b border-border bg-bg/90 backdrop-blur">
        <div className="mx-auto flex h-14 w-full max-w-6xl items-center justify-between gap-4 px-5">
          <div className="flex items-center gap-3">
            <div className="flex h-8 w-8 items-center justify-center rounded-md bg-accent-soft text-accent">
              <Link2 className="h-4.5 w-4.5" />
            </div>
            <div className="flex items-baseline gap-2">
              <span className="text-sm font-semibold tracking-wide text-fg">Threadline</span>
              <span className="hidden text-xs text-fg-faint sm:inline">
                dev history → portable context
              </span>
            </div>
          </div>
          <div className="flex items-center gap-4">
            {route.name !== "import" && (
              <button
                type="button"
                onClick={() => setRoute({ name: "import" })}
                className="btn-ghost text-xs"
              >
                <Server className="h-3.5 w-3.5" />
                New analysis
              </button>
            )}
            <BackendIndicator state={backend} />
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-6xl flex-1 px-5 py-6">
        {route.name === "import" && <ImportPage onAnalyze={startAnalysis} />}
        {route.name === "analyze" && (
          <AnalyzePage
            sessionId={route.sessionId}
            project={route.project}
            sourceSessionIds={route.sourceSessionIds}
            onDone={route.onDone}
          />
        )}
        {route.name === "context" && (
          <ContextPage
            sessionId={route.sessionId}
            project={route.project}
            sourceSessionIds={route.sourceSessionIds}
            initialSession={route.initialSession}
          />
        )}
      </main>

      <footer className="border-t border-border py-3">
        <p className="mx-auto w-full max-w-6xl px-5 text-xs text-fg-faint">
          Threadline — context extracted from local OpenCode history. No data
          leaves this machine.
        </p>
      </footer>
    </div>
  );
}
