import type { ContextItem, EvidenceRef } from "@schemas/context";
import { Trash2 } from "lucide-react";
import Badge from "../common/Badge";
import EvidenceChips from "./EvidenceChips";
import { CONFIDENCE_OPTIONS, STATUS_OPTIONS } from "../../lib/context";

const confidenceTone = { high: "ok", medium: "warn", low: "danger" } as const;
const statusTone = { active: "ok", resolved: "neutral", uncertain: "warn" } as const;
const kindTone = { observed: "cyan", derived: "neutral", inferred: "violet" } as const;

interface ContextItemEditorProps {
  item: ContextItem;
  onChange: (patch: Partial<ContextItem>) => void;
  onRemove: () => void;
  onViewEvidence: (ref: EvidenceRef, item: ContextItem) => void;
  index: number;
}

/**
 * Editable row for one context item: summary, confidence, status, kind badge,
 * and evidence references.
 */
export default function ContextItemEditor({
  item,
  onChange,
  onRemove,
  onViewEvidence,
  index,
}: ContextItemEditorProps) {
  return (
    <div className="rounded-lg border border-border bg-surface-2 p-3.5">
      <div className="flex items-start gap-3">
        <span className="mt-0.5 select-none font-mono text-[11px] leading-6 text-fg-faint">
          {String(index + 1).padStart(2, "0")}
        </span>
        <div className="min-w-0 flex-1">
          <textarea
            className="w-full resize-y rounded-md border border-transparent bg-transparent px-2 py-1 text-sm text-fg transition-colors placeholder:text-fg-faint hover:border-border focus:border-accent focus:bg-surface-3 focus:outline-none focus:ring-1 focus:ring-accent/40"
            rows={2}
            placeholder="Statement summary…"
            value={item.summary}
            onChange={(e) => onChange({ summary: e.target.value })}
            spellCheck={false}
          />

          <div className="mt-2 flex flex-wrap items-center gap-2 pl-2">
            <Badge tone={confidenceTone[item.confidence]}>
              {item.confidence}
            </Badge>
            <select
              className="rounded-md border border-border-strong bg-surface-3 px-1.5 py-0.5 text-[11px] text-fg-muted focus:border-accent focus:outline-none"
              value={item.confidence}
              onChange={(e) => onChange({ confidence: e.target.value as ContextItem["confidence"] })}
              aria-label="Confidence"
            >
              {CONFIDENCE_OPTIONS.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>

            <Badge tone={statusTone[item.status]}>{item.status}</Badge>
            <select
              className="rounded-md border border-border-strong bg-surface-3 px-1.5 py-0.5 text-[11px] text-fg-muted focus:border-accent focus:outline-none"
              value={item.status}
              onChange={(e) => onChange({ status: e.target.value as ContextItem["status"] })}
              aria-label="Status"
            >
              {STATUS_OPTIONS.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>

            <Badge tone={kindTone[item.kind]} title="How this item was produced">
              {item.kind}
            </Badge>
          </div>

          <div className="mt-2.5 border-t border-border/60 pl-2 pt-2.5">
            <EvidenceChips
              evidence={item.evidence}
              onChange={(evidence) => onChange({ evidence })}
              onView={(ref) => onViewEvidence(ref, item)}
            />
          </div>
        </div>
        <button
          type="button"
          className="rounded p-1 text-fg-faint transition-colors hover:bg-danger/15 hover:text-danger"
          onClick={onRemove}
          title="Remove item"
          aria-label={`Remove item ${item.id}`}
        >
          <Trash2 className="h-4 w-4" />
        </button>
      </div>
    </div>
  );
}
