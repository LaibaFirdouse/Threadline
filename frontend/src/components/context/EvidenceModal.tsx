import type { EvidenceRef } from "@schemas/context";
import Modal from "../common/Modal";
import Button from "../common/Button";
import { copyToClipboard } from "../../lib/clipboard";
import { useState } from "react";
import { Check } from "lucide-react";

interface EvidenceModalProps {
  refs: EvidenceRef[]; // all refs shown for this item
  initialIndex: number;
  onClose: () => void;
}

/**
 * Viewer for an evidence reference. The frozen API exposes no endpoint for
 * the underlying HistoryEvent content, so this shows the reference itself:
 * the canonical event id and its optional description.
 */
export default function EvidenceModal({ refs, initialIndex, onClose }: EvidenceModalProps) {
  const [index, setIndex] = useState(Math.min(Math.max(initialIndex, 0), Math.max(refs.length - 1, 0)));
  const ref = refs[index];
  const [copied, setCopied] = useState(false);

  const copy = async () => {
    if (!ref) return;
    const ok = await copyToClipboard(ref.eventId);
    setCopied(ok);
    window.setTimeout(() => setCopied(false), 1500);
  };

  if (!ref) return null;

  return (
    <Modal
      title="Evidence reference"
      onClose={onClose}
      width="max-w-md"
      footer={
        <>
          {refs.length > 1 && (
            <span className="mr-auto self-center text-xs text-fg-faint">
              {index + 1} / {refs.length}
            </span>
          )}
          <Button variant="secondary" onClick={onClose}>
            Close
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        {refs.length > 1 && (
          <div className="flex gap-1">
            {refs.map((r, i) => (
              <button
                key={`${r.eventId}-${i}`}
                type="button"
                className={`h-1.5 flex-1 rounded-full transition-colors ${
                  i === index ? "bg-accent" : "bg-surface-3 hover:bg-border-strong"
                }`}
                aria-label={`Show reference ${i + 1}`}
                onClick={() => setIndex(i)}
              />
            ))}
          </div>
        )}
        <div>
          <span className="label">Event id (canonical HistoryEvent.id)</span>
          <code className="block break-all rounded-md border border-border-strong bg-surface-3 px-3 py-2 font-mono text-xs text-accent">
            {ref.eventId}
          </code>
        </div>
        <div>
          <span className="label">Description</span>
          <p className="rounded-md border border-border bg-surface-2 px-3 py-2 text-sm text-fg-muted">
            {ref.description || "—"}
          </p>
        </div>
        <p className="text-xs text-fg-faint">
          The referenced event lives in the local OpenCode history. Threadline's
          API exposes no raw-event endpoint, so only the reference is shown here.
        </p>
        <Button variant="secondary" onClick={() => void copy()} icon={copied ? <Check className="h-4 w-4" /> : undefined}>
          {copied ? "Copied" : "Copy event id"}
        </Button>
      </div>
    </Modal>
  );
}
