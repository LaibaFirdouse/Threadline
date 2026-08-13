import { useState } from "react";
import { ClipboardCopy, FileJson, FileText } from "lucide-react";
import Modal from "../common/Modal";
import Button from "../common/Button";
import StatusMessage from "../common/StatusMessage";
import { exportAoContext } from "../../api/client";
import type { AoExportFormat } from "../../types";
import { copyToClipboard, saveTextFile } from "../../lib/clipboard";

interface ExportModalProps {
  sessionId: string;
  onClose: () => void;
}

type RunState = { busy: false } | { busy: true; format: AoExportFormat } | { busy: false; message: string; kind: "success" | "error" };

const FILENAME_BY_FORMAT: Record<AoExportFormat, string> = {
  clipboard: "ao-context.txt",
  markdown: "ao-context.md",
  json: "ao-context.json",
};

/**
 * Generate AO Context modal: copy-to-clipboard / save-as-Markdown /
 * save-as-JSON, all driven by POST /api/sessions/:id/export/ao.
 * Clipboard writing is a frontend concern.
 */
export default function ExportModal({ sessionId, onClose }: ExportModalProps) {
  const [state, setState] = useState<RunState>({ busy: false });

  const run = async (format: AoExportFormat) => {
    setState({ busy: true, format });
    try {
      const result = await exportAoContext(sessionId, format);
      if (format === "clipboard") {
        const ok = await copyToClipboard(result.artifact);
        setState(
          ok
            ? { busy: false, kind: "success", message: "AO context copied to the clipboard." }
            : { busy: false, kind: "error", message: "Copy failed — your browser blocked the clipboard." }
        );
      } else {
        const saved = await saveTextFile(FILENAME_BY_FORMAT[format], result.artifact);
        if (saved.saved) {
          setState({ busy: false, kind: "success", message: `Saved to ${saved.path}` });
        } else {
          setState({
            busy: false,
            kind: "error",
            message: saved.canceled ? "Save cancelled." : `Could not save the file: ${saved.error ?? "unknown error"}`,
          });
        }
      }
    } catch (err) {
      setState({
        busy: false,
        kind: "error",
        message: err instanceof Error ? err.message : "Export failed.",
      });
    }
  };

  return (
    <Modal
      title="Generate AO Context"
      onClose={onClose}
      width="max-w-md"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Close
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <p className="text-sm text-fg-muted">
          Render an AO-ready continuation artifact from the current context.
          Choose how you want it delivered:
        </p>

        <div className="grid gap-2">
          <button
            type="button"
            className="flex items-center gap-3 rounded-md border border-border-strong bg-surface-2 px-4 py-3 text-left transition-colors hover:border-accent hover:bg-surface-3 disabled:opacity-50"
            disabled={state.busy}
            onClick={() => void run("clipboard")}
          >
            <ClipboardCopy className="h-4 w-4 text-accent" />
            <span>
              <span className="block text-sm font-medium text-fg">Copy to clipboard</span>
              <span className="block text-xs text-fg-muted">Portable continuation snippet, ready to paste</span>
            </span>
            {state.busy && state.format === "clipboard" && (
              <span className="ml-auto text-xs text-fg-faint">working…</span>
            )}
          </button>

          <button
            type="button"
            className="flex items-center gap-3 rounded-md border border-border-strong bg-surface-2 px-4 py-3 text-left transition-colors hover:border-accent hover:bg-surface-3 disabled:opacity-50"
            disabled={state.busy}
            onClick={() => void run("markdown")}
          >
            <FileText className="h-4 w-4 text-accent" />
            <span>
              <span className="block text-sm font-medium text-fg">Save as Markdown</span>
              <span className="block text-xs text-fg-muted">ao-context.md — continuation artifact</span>
            </span>
            {state.busy && state.format === "markdown" && (
              <span className="ml-auto text-xs text-fg-faint">working…</span>
            )}
          </button>

          <button
            type="button"
            className="flex items-center gap-3 rounded-md border border-border-strong bg-surface-2 px-4 py-3 text-left transition-colors hover:border-accent hover:bg-surface-3 disabled:opacity-50"
            disabled={state.busy}
            onClick={() => void run("json")}
          >
            <FileJson className="h-4 w-4 text-accent" />
            <span>
              <span className="block text-sm font-medium text-fg">Save as JSON</span>
              <span className="block text-xs text-fg-muted">ao-context.json — structured DevelopmentContext</span>
            </span>
            {state.busy && state.format === "json" && (
              <span className="ml-auto text-xs text-fg-faint">working…</span>
            )}
          </button>
        </div>

        {state.busy && <p className="text-xs text-fg-muted">Generating artifact…</p>}
        {!state.busy && "message" in state && state.message && (
          <StatusMessage kind={state.kind}>{state.message}</StatusMessage>
        )}
      </div>
    </Modal>
  );
}
