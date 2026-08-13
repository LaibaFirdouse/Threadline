import { useState } from "react";
import { ExternalLink, Plus, X } from "lucide-react";
import type { EvidenceRef } from "@schemas/context";

interface EvidenceChipsProps {
  evidence: EvidenceRef[];
  onChange: (evidence: EvidenceRef[]) => void;
  onView: (ref: EvidenceRef) => void;
  readOnly?: boolean;
}

/**
 * Evidence reference chips: clickable to view the referenced event, removable
 * when editable, plus an inline form to attach another event reference.
 */
export default function EvidenceChips({ evidence, onChange, onView, readOnly = false }: EvidenceChipsProps) {
  const [adding, setAdding] = useState(false);
  const [eventId, setEventId] = useState("");
  const [description, setDescription] = useState("");

  const add = () => {
    const id = eventId.trim();
    if (!id) return;
    onChange([...evidence, { eventId: id, description: description.trim() || undefined }]);
    setEventId("");
    setDescription("");
    setAdding(false);
  };

  return (
    <div className="flex flex-wrap items-center gap-1.5">
      {evidence.map((ref, idx) => (
        <span
          key={`${ref.eventId}-${idx}`}
          className="inline-flex max-w-full items-center gap-1 rounded-full border border-accent/40 bg-accent-soft px-2 py-0.5 text-[11px] text-accent"
        >
          <button
            type="button"
            onClick={() => onView(ref)}
            className="inline-flex min-w-0 items-center gap-1 hover:underline"
            title={ref.description ? `${ref.description}\n${ref.eventId}` : ref.eventId}
          >
            <ExternalLink className="h-3 w-3 shrink-0" />
            <span className="truncate font-mono">{ref.eventId}</span>
          </button>
          {!readOnly && (
            <button
              type="button"
              className="shrink-0 rounded-full p-0.5 text-accent/70 hover:bg-accent/20 hover:text-accent"
              aria-label={`Remove evidence ${ref.eventId}`}
              onClick={() => onChange(evidence.filter((_, i) => i !== idx))}
            >
              <X className="h-3 w-3" />
            </button>
          )}
        </span>
      ))}

      {!readOnly && !adding && (
        <button
          type="button"
          className="inline-flex items-center gap-1 rounded-full border border-dashed border-border-strong px-2 py-0.5 text-[11px] text-fg-muted hover:border-accent hover:text-accent"
          onClick={() => setAdding(true)}
        >
          <Plus className="h-3 w-3" /> evidence
        </button>
      )}

      {!readOnly && adding && (
        <span className="inline-flex flex-wrap items-center gap-1.5 rounded-md border border-border-strong bg-surface-2 p-1.5">
          <input
            className="input w-48 !py-1 font-mono text-[11px]"
            placeholder="eventId"
            value={eventId}
            onChange={(e) => setEventId(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") add();
              if (e.key === "Escape") setAdding(false);
            }}
            autoFocus
          />
          <input
            className="input w-40 !py-1 text-[11px]"
            placeholder="description (optional)"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") add();
              if (e.key === "Escape") setAdding(false);
            }}
          />
          <button type="button" className="btn-primary !px-2 !py-1 text-[11px]" onClick={add}>
            Add
          </button>
          <button
            type="button"
            className="rounded p-1 text-fg-muted hover:bg-surface-3 hover:text-fg"
            onClick={() => setAdding(false)}
            aria-label="Cancel"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </span>
      )}
    </div>
  );
}
