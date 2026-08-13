import { Check, CircleDashed, X } from "lucide-react";

export interface StepState {
  label: string;
  status: "pending" | "active" | "done" | "error";
  hint?: string;
}

function StepIcon({ status }: { status: StepState["status"] }) {
  switch (status) {
    case "done":
      return (
        <span className="flex h-6 w-6 items-center justify-center rounded-full border border-ok/50 bg-ok/15 text-ok">
          <Check className="h-3.5 w-3.5" />
        </span>
      );
    case "active":
      return (
        <span className="flex h-6 w-6 items-center justify-center rounded-full border border-accent bg-accent-soft text-accent">
          <span className="h-2 w-2 rounded-full bg-accent tl-pulse-dot" />
        </span>
      );
    case "error":
      return (
        <span className="flex h-6 w-6 items-center justify-center rounded-full border border-danger/50 bg-danger/15 text-danger">
          <X className="h-3.5 w-3.5" />
        </span>
      );
    default:
      return (
        <span className="flex h-6 w-6 items-center justify-center rounded-full border border-border-strong text-fg-faint">
          <CircleDashed className="h-3.5 w-3.5" />
        </span>
      );
  }
}

interface ProgressStepsProps {
  steps: StepState[];
}

/**
 * Vertical staged-progress list used during analysis. The labels are the
 * exact pipeline stages defined in the frontend contract.
 */
export default function ProgressSteps({ steps }: ProgressStepsProps) {
  const doneCount = steps.filter((s) => s.status === "done").length;
  const pct = steps.length ? Math.round((doneCount / steps.length) * 100) : 0;

  return (
    <div>
      <div className="mb-4 flex items-center gap-3">
        <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-3">
          <div
            className="h-full rounded-full bg-accent transition-all duration-500"
            style={{ width: `${pct}%` }}
          />
        </div>
        <span className="text-xs tabular-nums text-fg-muted">{pct}%</span>
      </div>
      <ol className="space-y-1">
        {steps.map((step, i) => (
          <li key={step.label} className="flex items-center gap-3">
            <StepIcon status={step.status} />
            <span
              className={`text-sm ${
                step.status === "active"
                  ? "font-medium text-fg"
                  : step.status === "done"
                    ? "text-fg"
                    : step.status === "error"
                      ? "text-danger"
                      : "text-fg-faint"
              }`}
            >
              {step.label}
            </span>
            {step.hint && <span className="ml-auto text-xs text-fg-faint">{step.hint}</span>}
            {i < steps.length - 1 && (
              <span className="sr-only">—</span>
            )}
          </li>
        ))}
      </ol>
    </div>
  );
}
