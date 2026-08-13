import { useEffect, useRef, useState } from "react";
import { FileSearch, GitBranch } from "lucide-react";
import Card from "../components/common/Card";
import ErrorBanner from "../components/common/ErrorBanner";
import ProgressSteps, { type StepState } from "../components/analysis/ProgressSteps";
import { analyzeSession, ApiError, getSession } from "../api/client";
import type { Repository, SessionStatus, ThreadlineSession } from "../types";
import { repoNameFromPath, truncateId } from "../lib/format";

interface AnalyzePageProps {
  sessionId: string;
  project: Repository;
  sourceSessionIds: string[];
  onDone: (session: ThreadlineSession) => void;
}

/** Exact pipeline stage labels (frontend contract). */
const STAGE_LABELS = [
  "Discovering project",
  "Reading OpenCode sessions",
  "Normalizing development history",
  "Extracting development context",
  "Validating evidence",
  "Preparing portable context",
] as const;

const STATUS_TO_STAGE: Record<SessionStatus, number> = {
  pending: -1,
  discovering: 0,
  reading: 1,
  normalizing: 2,
  extracting: 3,
  validating: 4,
  preparing: 5,
  ready: 6,
  failed: -2,
};

const POLL_MS = 700;

/**
 * Analysis screen: kicks off POST /api/sessions/:id/analyze and polls
 * GET /api/sessions/:id to render the exact staged progress. Navigates to the
 * Context screen when the session reaches `ready`.
 */
export default function AnalyzePage({ sessionId, project, sourceSessionIds, onDone }: AnalyzePageProps) {
  const [stage, setStage] = useState<number>(-1);
  const [error, setError] = useState<string | null>(null);
  const [attempt, setAttempt] = useState(0);
  const finishedRef = useRef(false);

  useEffect(() => {
    finishedRef.current = false;
    setError(null);
    setStage(-1);

    // Kick off analysis without awaiting so polling can show progress while
    // the (synchronous for MVP) backend pipeline runs.
    analyzeSession(sessionId).catch((err: unknown) => {
      if (err instanceof ApiError && err.code === "conflict") {
        // Already running — polling below will track it.
        return;
      }
      if (finishedRef.current) return;
      setError(err instanceof Error ? err.message : "Analysis request failed.");
    });

    const timer = window.setInterval(() => {
      getSession(sessionId)
        .then((session) => {
          if (finishedRef.current) return;
          if (session.status === "failed") {
            finishedRef.current = true;
            setStage(-2);
            setError(session.error || "Analysis failed.");
            return;
          }
          setStage(STATUS_TO_STAGE[session.status] ?? -1);
          if (session.status === "ready") {
            finishedRef.current = true;
            // Brief pause on the completed state before navigating.
            window.setTimeout(() => onDone(session), 600);
          }
        })
        .catch((err: unknown) => {
          if (finishedRef.current) return;
          setError(err instanceof Error ? err.message : "Could not poll analysis progress.");
        });
    }, POLL_MS);

    return () => window.clearInterval(timer);
    // Re-run when the user retries (attempt) or the session changes.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sessionId, attempt]);

  const steps: StepState[] = STAGE_LABELS.map((label, i) => ({
    label,
    status:
      stage === 6
        ? "done"
        : stage < 0
          ? i === 0 && !error
            ? "active"
            : "pending"
          : i < stage
            ? "done"
            : i === stage
              ? "active"
              : "pending",
    hint:
      i < stage || stage === 6
        ? "done"
        : i === stage && stage >= 0
          ? "working…"
          : undefined,
  }));

  const retry = () => {
    finishedRef.current = false;
    setAttempt((a) => a + 1);
  };

  return (
    <div className="mx-auto max-w-2xl">
      <div className="mb-6 flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-fg">Analyzing project history</h1>
          <p className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-fg-muted">
            <span className="inline-flex items-center gap-1">
              <GitBranch className="h-3 w-3" />
              {repoNameFromPath(project.path)}
            </span>
            <span className="font-mono" title={sessionId}>
              session {truncateId(sessionId, 12, 6)}
            </span>
            <span>
              {sourceSessionIds.length} source session
              {sourceSessionIds.length === 1 ? "" : "s"}
            </span>
          </p>
        </div>
      </div>

      <Card>
        {error && stage !== -2 ? (
          <div className="space-y-4">
            <ErrorBanner
              message="Lost contact with the backend"
              detail={error}
              onRetry={retry}
            />
            <p className="text-xs text-fg-muted">
              The analysis pipeline keeps running on the backend. Click Retry to
              resume tracking it.
            </p>
          </div>
        ) : (
          <ProgressSteps steps={steps} />
        )}

        {stage === -2 && (
          <div className="space-y-4">
            <ErrorBanner message="Analysis failed" detail={error ?? undefined} onRetry={retry} />
          </div>
        )}

        {stage === 6 && !error && (
          <div className="mt-4 flex items-center gap-2 rounded-md border border-ok/40 bg-ok/10 px-3 py-2 text-sm text-ok">
            <FileSearch className="h-4 w-4" />
            Context is ready — opening the review screen…
          </div>
        )}
      </Card>

      <p className="mt-4 text-center text-xs text-fg-faint">
        Analysis reads local session history, normalizes it into canonical
        events, and validates every extracted statement against its evidence.
      </p>
    </div>
  );
}
