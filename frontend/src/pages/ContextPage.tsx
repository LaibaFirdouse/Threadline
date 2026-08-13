import { useCallback, useEffect, useRef, useState } from "react";
import {
  FileCheck2,
  FileDown,
  FileText,
  GitBranch,
  Save,
  Sparkles,
} from "lucide-react";
import Button from "../components/common/Button";
import ErrorBanner from "../components/common/ErrorBanner";
import EmptyState from "../components/common/EmptyState";
import StatusMessage from "../components/common/StatusMessage";
import Spinner from "../components/common/Spinner";
import ContextSection from "../components/context/ContextSection";
import AddItemModal from "../components/context/AddItemModal";
import EvidenceModal from "../components/context/EvidenceModal";
import ExportModal from "../components/context/ExportModal";
import { getSession, putSessionContext, saveSessionToProject } from "../api/client";
import type { Repository, ThreadlineSession } from "../types";
import type { ContextItem, DevelopmentContext, EvidenceRef } from "@schemas/context";
import {
  emptyContext,
  SECTION_KEYS,
  SECTION_TITLES,
  updateSection,
  type SectionKey,
} from "../lib/context";
import { repoNameFromPath, truncateId } from "../lib/format";

interface ContextPageProps {
  sessionId: string;
  project: Repository;
  sourceSessionIds: string[];
  initialSession: ThreadlineSession | null;
}

interface EvidenceSelection {
  ref: EvidenceRef;
  all: EvidenceRef[];
}

/**
 * Context screen: review and edit the ten extracted sections, persist edits
 * (PUT context), save to the project (.threadline/), and export an AO-ready
 * artifact.
 */
export default function ContextPage({
  sessionId,
  project,
  sourceSessionIds,
  initialSession,
}: ContextPageProps) {
  const [loading, setLoading] = useState(!initialSession?.context);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [session, setSession] = useState<ThreadlineSession | null>(initialSession);

  const [context, setContext] = useState<DevelopmentContext>(
    initialSession?.context ?? emptyContext()
  );
  const [dirty, setDirty] = useState(false);
  const mounted = useRef(true);

  // ---- load / reload -------------------------------------------------------
  const load = useCallback(() => {
    setLoading(true);
    setLoadError(null);
    getSession(sessionId)
      .then((s) => {
        if (!mounted.current) return;
        setSession(s);
        if (s.context) setContext(s.context);
      })
      .catch((err: unknown) => {
        if (!mounted.current) return;
        setLoadError(err instanceof Error ? err.message : "Could not load the session.");
      })
      .finally(() => {
        if (mounted.current) setLoading(false);
      });
  }, [sessionId]);

  useEffect(() => {
    mounted.current = true;
    if (!initialSession?.context) load();
    return () => {
      mounted.current = false;
    };
  }, [initialSession?.context, load]);

  const handleContextChange = (next: DevelopmentContext) => {
    setContext(next);
    setDirty(true);
  };

  // ---- save changes (PUT) ---------------------------------------------------
  const [saving, setSaving] = useState(false);
  const [putResult, setPutResult] = useState<{ kind: "success" | "error"; message: string } | null>(null);

  const flushEdits = useCallback(async (): Promise<boolean> => {
    if (!dirty) return true;
    setSaving(true);
    setPutResult(null);
    try {
      await putSessionContext(sessionId, context);
      setDirty(false);
      setPutResult({ kind: "success", message: "Changes saved to the session." });
      return true;
    } catch (err) {
      setPutResult({
        kind: "error",
        message: err instanceof Error ? err.message : "Could not save changes.",
      });
      return false;
    } finally {
      setSaving(false);
    }
  }, [dirty, context, sessionId]);

  // ---- save to project (POST save) ------------------------------------------
  const [projectSave, setProjectSave] = useState<
    { kind: "success" | "error"; message: string; written?: string[] } | null
  >(null);
  const [projectSaving, setProjectSaving] = useState(false);

  const saveToProject = async () => {
    setProjectSave(null);
    setProjectSaving(true);
    try {
      const ok = await flushEdits();
      if (!ok) {
        setProjectSave({
          kind: "error",
          message: "Fix the pending changes before saving to the project.",
        });
        return;
      }
      const result = await saveSessionToProject(sessionId);
      setProjectSave({
        kind: "success",
        message: `Wrote ${result.written.length} file${result.written.length === 1 ? "" : "s"} · context v${result.manifest.contextVersion}`,
        written: result.written,
      });
    } catch (err) {
      setProjectSave({
        kind: "error",
        message: err instanceof Error ? err.message : "Could not save to the project.",
      });
    } finally {
      setProjectSaving(false);
    }
  };

  // ---- export ---------------------------------------------------------------
  const [exportOpen, setExportOpen] = useState(false);

  // ---- evidence viewer -------------------------------------------------------
  const [evidenceSelection, setEvidenceSelection] = useState<EvidenceSelection | null>(null);

  // ---- add item ---------------------------------------------------------------
  const [addSection, setAddSection] = useState<SectionKey | null>(null);

  const addItem = (item: ContextItem, section: SectionKey) => {
    setContext((prev) => updateSection(prev, section, [...prev[section], item]));
    setDirty(true);
    setAddSection(null);
  };

  // ---------------------------------------------------------------------------
  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center gap-3 py-24">
        <Spinner className="h-6 w-6" />
        <p className="text-sm text-fg-muted">Loading extracted context…</p>
      </div>
    );
  }

  if (loadError) {
    return (
      <div className="mx-auto max-w-xl">
        <ErrorBanner message="Could not load the session context" detail={loadError} onRetry={load} />
      </div>
    );
  }

  if (!session) {
    return (
      <div className="mx-auto max-w-xl">
        <ErrorBanner message="Session not found" onRetry={load} />
      </div>
    );
  }

  const itemCount = SECTION_KEYS.reduce((n, k) => n + (context[k]?.length ?? 0), 0);

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-xl font-semibold text-fg">Development context</h1>
          <p className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-fg-muted">
            <span className="inline-flex items-center gap-1">
              <GitBranch className="h-3 w-3" />
              {repoNameFromPath(project.path)}
            </span>
            <span className="font-mono" title={sessionId}>
              {truncateId(sessionId, 12, 6)}
            </span>
            <span>
              {itemCount} items across {SECTION_KEYS.length} sections
            </span>
            <span>
              {sourceSessionIds.length} source session
              {sourceSessionIds.length === 1 ? "" : "s"}
            </span>
            {dirty && <span className="text-warn">· unsaved changes</span>}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="secondary" loading={saving} onClick={() => void flushEdits()} icon={<Save className="h-4 w-4" />}>
            {saving ? "Saving…" : dirty ? "Save changes" : "Saved"}
          </Button>
          <Button
            variant="secondary"
            loading={projectSaving}
            onClick={() => void saveToProject()}
            icon={<FileCheck2 className="h-4 w-4" />}
          >
            Save to Project
          </Button>
          <Button variant="primary" onClick={() => setExportOpen(true)} icon={<Sparkles className="h-4 w-4" />}>
            Generate AO Context
          </Button>
        </div>
      </div>

      <div className="flex flex-wrap gap-1.5">
        {SECTION_KEYS.map((key) => {
          const count = context[key]?.length ?? 0;
          return (
            <a
              key={key}
              href={`#section-${key}`}
              className="chip border-border-strong bg-surface-2 text-fg-muted transition-colors hover:border-accent hover:text-accent"
            >
              {SECTION_TITLES[key]}
              <span className="text-fg-faint">{count}</span>
            </a>
          );
        })}
      </div>

      {putResult && (
        <StatusMessage kind={putResult.kind === "success" ? "success" : "error"}>
          {putResult.message}
        </StatusMessage>
      )}

      {projectSave && (
        <StatusMessage kind={projectSave.kind === "success" ? "success" : "error"}>
          <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span>{projectSave.message}</span>
            {projectSave.written && (
              <span className="flex flex-wrap gap-1">
                {projectSave.written.map((f) => (
                  <code key={f} className="rounded bg-surface-3 px-1.5 py-0.5 font-mono text-[11px] text-fg-muted">
                    {f}
                  </code>
                ))}
              </span>
            )}
          </span>
        </StatusMessage>
      )}

      {itemCount === 0 ? (
        <EmptyState
          icon={<FileText className="h-8 w-8" />}
          title="No context extracted"
          description="The backend produced no context items for this session. You can add items manually or re-run the analysis."
        />
      ) : (
        <div className="space-y-5">
          {SECTION_KEYS.map((key) => (
            <div key={key} id={`section-${key}`} className="scroll-mt-20">
              <ContextSection
                section={key}
                context={context}
                onChange={handleContextChange}
                onViewEvidence={(ref, item) => setEvidenceSelection({ ref, all: item.evidence })}
                onAddItem={setAddSection}
              />
            </div>
          ))}
        </div>
      )}

      <div className="flex items-center justify-between border-t border-border pt-4">
        <p className="text-xs text-fg-faint">
          Save to Project writes <code className="font-mono">.threadline/context.md</code> +{" "}
          <code className="font-mono">manifest.json</code> into the repository worktree.
        </p>
        <Button variant="ghost" onClick={() => setExportOpen(true)} icon={<FileDown className="h-4 w-4" />}>
          Export AO context
        </Button>
      </div>

      {addSection && (
        <AddItemModal section={addSection} onAdd={addItem} onClose={() => setAddSection(null)} />
      )}

      {evidenceSelection && (
        <EvidenceModal
          refs={evidenceSelection.all}
          initialIndex={Math.max(
            evidenceSelection.all.findIndex((r) => r.eventId === evidenceSelection.ref.eventId),
            0
          )}
          onClose={() => setEvidenceSelection(null)}
        />
      )}

      {exportOpen && <ExportModal sessionId={sessionId} onClose={() => setExportOpen(false)} />}
    </div>
  );
}
