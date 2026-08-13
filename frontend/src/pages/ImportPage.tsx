import { useCallback, useState } from "react";
import { Activity, FolderSearch, PlayCircle, RefreshCw } from "lucide-react";
import Card from "../components/common/Card";
import Button from "../components/common/Button";
import ErrorBanner from "../components/common/ErrorBanner";
import EmptyState from "../components/common/EmptyState";
import RepositoryPicker, { inspectErrorMessage } from "../components/import/RepositoryPicker";
import GitInfoPanel from "../components/import/GitInfoPanel";
import SessionSelector from "../components/import/SessionSelector";
import {
  ApiError,
  confirmOpenCodeSelection,
  discoverOpenCodeCandidates,
  inspectProject,
} from "../api/client";
import type {
  DiscoveredSession,
  GitInfo,
  InspectProjectResponse,
  Repository,
} from "../types";
import { formatTimeRange } from "../lib/format";

interface ImportPageProps {
  onAnalyze: (sessionId: string, project: Repository, sourceSessionIds: string[]) => void;
}

/**
 * Import screen: pick a repository, inspect it (git info), discover OpenCode
 * sessions, confirm a selection, then kick off analysis.
 */
export default function ImportPage({ onAnalyze }: ImportPageProps) {
  const [path, setPath] = useState("");
  const [inspecting, setInspecting] = useState(false);
  const [inspectError, setInspectError] = useState<string | null>(null);

  const [repository, setRepository] = useState<Repository | null>(null);
  const [git, setGit] = useState<GitInfo | null>(null);

  const [discovering, setDiscovering] = useState(false);
  const [discoverError, setDiscoverError] = useState<string | null>(null);
  const [candidates, setCandidates] = useState<DiscoveredSession[]>([]);
  const [selected, setSelected] = useState<Set<string>>(new Set());

  const [confirming, setConfirming] = useState(false);
  const [confirmError, setConfirmError] = useState<string | null>(null);

  const runInspect = useCallback(async () => {
    const trimmed = path.trim();
    if (!trimmed) {
      setInspectError("Enter an absolute path to a local git repository.");
      return;
    }
    // Relative paths are resolved against the backend cwd and will fail
    // confusingly ("directory does not exist"). Require absolute input.
    const isAbsolute =
      trimmed.startsWith("/") ||
      /^[A-Za-z]:[\\/]/.test(trimmed) ||
      trimmed.startsWith("\\\\");
    if (!isAbsolute) {
      setInspectError("Path must be absolute (e.g. /home/you/project), not a relative folder name.");
      return;
    }
    setInspecting(true);
    setInspectError(null);
    setDiscoverError(null);
    setConfirmError(null);
    try {
      const result: InspectProjectResponse = await inspectProject(trimmed);
      setRepository(result.repository);
      setGit(result.git);
      // Auto-run discovery after a successful inspect.
      void runDiscover(result.repository.id);
    } catch (err) {
      setRepository(null);
      setGit(null);
      setCandidates([]);
      setSelected(new Set());
      setInspectError(inspectErrorMessage(err));
    } finally {
      setInspecting(false);
    }
  }, [path]);

  const runDiscover = useCallback(async (projectId?: string) => {
    const id = projectId ?? repository?.id;
    if (!id) return;
    setDiscovering(true);
    setDiscoverError(null);
    try {
      const result = await discoverOpenCodeCandidates(id);
      setCandidates(result.candidates ?? []);
      setSelected(new Set());
    } catch (err) {
      setCandidates([]);
      setDiscoverError(err instanceof Error ? err.message : "Session discovery failed.");
    } finally {
      setDiscovering(false);
    }
  }, [repository?.id]);

  const toggleSession = (id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const toggleAll = (select: boolean) => {
    setSelected(select ? new Set(candidates.map((c) => c.id)) : new Set());
  };

  const analyze = async () => {
    if (!repository || selected.size === 0) return;
    setConfirming(true);
    setConfirmError(null);
    try {
      const sessionIds = [...selected];
      const result = await confirmOpenCodeSelection(repository.id, sessionIds);
      onAnalyze(result.session.id, result.session.project, result.session.sourceSessionIds);
    } catch (err) {
      setConfirmError(
        err instanceof ApiError ? err.message : "Could not start analysis."
      );
    } finally {
      setConfirming(false);
    }
  };

  const timeRange = candidates.length
    ? formatTimeRange(candidates.map((c) => c.timeCreated))
    : null;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-fg">Import project history</h1>
        <p className="mt-1 max-w-2xl text-sm text-fg-muted">
          Pick a local git repository. Threadline will discover the OpenCode
          sessions associated with it, then extract a portable development
          context — nothing leaves this machine.
        </p>
      </div>

      <Card
        title="1 · Select a repository"
        description="Absolute path to a local git worktree"
      >
        <RepositoryPicker
          value={path}
          onChange={(p) => {
            setPath(p);
            setInspectError(null);
          }}
          onInspect={() => void runInspect()}
          loading={inspecting}
          error={inspectError ?? undefined}
        />
        {repository && git && (
          <div className="mt-4">
            <GitInfoPanel repository={repository} git={git} />
          </div>
        )}
      </Card>

      <Card
        title="2 · OpenCode sessions"
        description={
          candidates.length > 0
            ? `${candidates.length} session${candidates.length === 1 ? "" : "s"} found · ${timeRange}`
            : "Discovered sessions for the selected repository"
        }
        actions={
          repository && (
            <Button
              variant="ghost"
              loading={discovering}
              onClick={() => void runDiscover()}
              icon={<RefreshCw className="h-3.5 w-3.5" />}
            >
              Refresh
            </Button>
          )
        }
      >
        {!repository ? (
          <EmptyState
            icon={<FolderSearch className="h-8 w-8" />}
            title="No repository selected yet"
            description="Inspect a repository above to discover its OpenCode sessions."
          />
        ) : discoverError ? (
          <ErrorBanner
            message="Could not discover OpenCode sessions"
            detail={discoverError}
            onRetry={() => void runDiscover()}
          />
        ) : discovering && candidates.length === 0 ? (
          <EmptyState
            icon={<Activity className="h-8 w-8 animate-pulse" />}
            title="Discovering OpenCode sessions…"
            description="Reading the local OpenCode history database (read-only)."
          />
        ) : candidates.length === 0 ? (
          <EmptyState
            title="No OpenCode sessions found"
            description="No sessions are associated with this repository in the local OpenCode history database."
          />
        ) : (
          <SessionSelector
            candidates={candidates}
            selected={selected}
            onToggle={toggleSession}
            onToggleAll={toggleAll}
            disabled={confirming}
          />
        )}

        {confirmError && <ErrorBanner message="Analysis could not start" detail={confirmError} className="mt-3" />}

        {repository && candidates.length > 0 && (
          <div className="mt-4 flex items-center justify-end gap-3 border-t border-border pt-4">
            <p className="text-xs text-fg-muted">
              {selected.size > 0
                ? `${selected.size} session${selected.size === 1 ? "" : "s"} selected`
                : "Select at least one session to continue"}
            </p>
            <Button
              variant="primary"
              loading={confirming}
              disabled={selected.size === 0 || confirming}
              onClick={() => void analyze()}
              icon={<PlayCircle className="h-4 w-4" />}
            >
              Analyze Project History
            </Button>
          </div>
        )}
      </Card>
    </div>
  );
}
