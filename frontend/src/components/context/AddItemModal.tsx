import { useState } from "react";
import type { ContextConfidence, ContextItemKind, ContextStatus, EvidenceRef } from "@schemas/context";
import { Plus, X } from "lucide-react";
import Modal from "../common/Modal";
import Button from "../common/Button";
import {
  CONFIDENCE_OPTIONS,
  KIND_OPTIONS,
  newItem,
  SECTION_TITLES,
  STATUS_OPTIONS,
  type SectionKey,
} from "../../lib/context";

interface AddItemModalProps {
  section: SectionKey;
  onAdd: (item: ReturnType<typeof newItem>, section: SectionKey) => void;
  onClose: () => void;
}

interface EvidenceDraft {
  eventId: string;
  description: string;
}

/**
 * Compose a new context item: summary, confidence, status, kind, and at least
 * one evidence reference (the contract requires non-empty evidence).
 */
export default function AddItemModal({ section, onAdd, onClose }: AddItemModalProps) {
  const [summary, setSummary] = useState("");
  const [confidence, setConfidence] = useState<ContextConfidence>("medium");
  const [status, setStatus] = useState<ContextStatus>("uncertain");
  const [kind, setKind] = useState<ContextItemKind>("derived");
  const [evidence, setEvidence] = useState<EvidenceDraft[]>([{ eventId: "", description: "" }]);
  const [error, setError] = useState<string | null>(null);

  const validEvidence = evidence.filter((e) => e.eventId.trim().length > 0);

  const submit = () => {
    if (!summary.trim()) {
      setError("Give the item a summary.");
      return;
    }
    if (validEvidence.length === 0) {
      setError("Every item requires at least one evidence reference (event id).");
      return;
    }
    const refs: EvidenceRef[] = validEvidence.map((e) => ({
      eventId: e.eventId.trim(),
      description: e.description.trim() || undefined,
    }));
    onAdd(newItem({ summary: summary.trim(), confidence, status, kind, evidence: refs }), section);
  };

  return (
    <Modal
      title={`Add item — ${SECTION_TITLES[section]}`}
      onClose={onClose}
      width="max-w-xl"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button variant="primary" onClick={submit}>
            Add item
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        <div>
          <label className="label" htmlFor="add-summary">
            Summary
          </label>
          <textarea
            id="add-summary"
            className="input resize-y"
            rows={3}
            placeholder="Statement the context should carry…"
            value={summary}
            onChange={(e) => setSummary(e.target.value)}
          />
        </div>

        <div className="grid grid-cols-3 gap-3">
          <div>
            <label className="label" htmlFor="add-confidence">
              Confidence
            </label>
            <select
              id="add-confidence"
              className="input"
              value={confidence}
              onChange={(e) => setConfidence(e.target.value as ContextConfidence)}
            >
              {CONFIDENCE_OPTIONS.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
          </div>
          <div>
            <label className="label" htmlFor="add-status">
              Status
            </label>
            <select
              id="add-status"
              className="input"
              value={status}
              onChange={(e) => setStatus(e.target.value as ContextStatus)}
            >
              {STATUS_OPTIONS.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>
          </div>
          <div>
            <label className="label" htmlFor="add-kind">
              Kind
            </label>
            <select
              id="add-kind"
              className="input"
              value={kind}
              onChange={(e) => setKind(e.target.value as ContextItemKind)}
            >
              {KIND_OPTIONS.map((k) => (
                <option key={k} value={k}>
                  {k}
                </option>
              ))}
            </select>
          </div>
        </div>

        <div>
          <label className="label">Evidence references (at least one required)</label>
          <div className="space-y-2">
            {evidence.map((row, idx) => (
              <div key={idx} className="flex items-center gap-2">
                <input
                  className="input font-mono"
                  placeholder="eventId (canonical HistoryEvent.id)"
                  value={row.eventId}
                  onChange={(e) =>
                    setEvidence((prev) =>
                      prev.map((r, i) => (i === idx ? { ...r, eventId: e.target.value } : r))
                    )
                  }
                />
                <input
                  className="input"
                  placeholder="description (optional)"
                  value={row.description}
                  onChange={(e) =>
                    setEvidence((prev) =>
                      prev.map((r, i) => (i === idx ? { ...r, description: e.target.value } : r))
                    )
                  }
                />
                <button
                  type="button"
                  className="shrink-0 rounded p-1.5 text-fg-faint hover:bg-danger/15 hover:text-danger"
                  onClick={() => setEvidence((prev) => prev.filter((_, i) => i !== idx))}
                  disabled={evidence.length === 1}
                  aria-label="Remove evidence row"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            ))}
          </div>
          <button
            type="button"
            className="mt-2 inline-flex items-center gap-1 text-xs font-medium text-accent hover:underline"
            onClick={() => setEvidence((prev) => [...prev, { eventId: "", description: "" }])}
          >
            <Plus className="h-3.5 w-3.5" /> Add another reference
          </button>
        </div>

        {error && <p className="text-xs text-danger">{error}</p>}
        <p className="text-xs text-fg-faint">
          Items must reference at least one canonical event (the backend
          rejects empty evidence). Kind marks how the statement was produced:
          observed / derived / inferred.
        </p>
      </div>
    </Modal>
  );
}
