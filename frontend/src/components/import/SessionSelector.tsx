import { Bot, CalendarClock, CheckSquare, MessagesSquare, Square } from "lucide-react";
import type { DiscoveredSession } from "../../types";
import { formatTimestamp, truncateId } from "../../lib/format";

interface SessionSelectorProps {
  candidates: DiscoveredSession[];
  selected: Set<string>;
  onToggle: (id: string) => void;
  onToggleAll: (selected: boolean) => void;
  disabled?: boolean;
}

function SessionRow({
  session,
  checked,
  onToggle,
  disabled,
}: {
  session: DiscoveredSession;
  checked: boolean;
  onToggle: () => void;
  disabled: boolean;
}) {
  return (
    <label
      className={`flex cursor-pointer items-start gap-3 rounded-md border px-3 py-2.5 transition-colors ${
        checked
          ? "border-accent/50 bg-accent-soft"
          : "border-border bg-surface-2 hover:border-border-strong"
      } ${disabled ? "cursor-not-allowed opacity-60" : ""}`}
    >
      <input
        type="checkbox"
        className="sr-only"
        checked={checked}
        onChange={onToggle}
        disabled={disabled}
      />
      <span className={`mt-0.5 ${checked ? "text-accent" : "text-fg-faint"}`}>
        {checked ? <CheckSquare className="h-4 w-4" /> : <Square className="h-4 w-4" />}
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium text-fg" title={session.title}>
          {session.title || "(untitled session)"}
        </span>
        <span className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-fg-muted">
          <span className="font-mono" title={session.id}>
            {truncateId(session.id, 12, 6)}
          </span>
          {session.agent && (
            <span className="inline-flex items-center gap-1">
              <Bot className="h-3 w-3" /> {session.agent}
            </span>
          )}
          {session.model && <span className="font-mono">{session.model}</span>}
          <span className="inline-flex items-center gap-1">
            <MessagesSquare className="h-3 w-3" /> {session.messageCount} msgs
          </span>
          <span className="text-fg-faint">{session.partCount} parts · {session.todoCount} todos</span>
          <span className="inline-flex items-center gap-1 text-fg-faint">
            <CalendarClock className="h-3 w-3" />
            {formatTimestamp(session.timeCreated)}
          </span>
        </span>
        {session.directory && (
          <span className="mt-0.5 block truncate font-mono text-[11px] text-fg-faint" title={session.directory}>
            {session.directory}
          </span>
        )}
      </span>
    </label>
  );
}

/**
 * Checkbox list of discovered OpenCode sessions with select-all support.
 */
export default function SessionSelector({
  candidates,
  selected,
  onToggle,
  onToggleAll,
  disabled = false,
}: SessionSelectorProps) {
  const allSelected = candidates.length > 0 && selected.size === candidates.length;
  const someSelected = selected.size > 0 && !allSelected;

  return (
    <div>
      <div className="mb-2 flex items-center justify-between">
        <button
          type="button"
          className="text-xs font-medium text-accent hover:underline disabled:opacity-50"
          disabled={disabled || candidates.length === 0}
          onClick={() => onToggleAll(!allSelected)}
        >
          {allSelected ? "Deselect all" : "Select all"}
        </button>
        <span className="text-xs text-fg-faint">
          {selected.size} of {candidates.length} selected
        </span>
      </div>
      <div
        className={`grid gap-2 ${someSelected ? "ring-2 ring-accent/40" : ""} ${
          candidates.length > 6 ? "max-h-[26rem] overflow-y-auto pr-1" : ""
        }`}
      >
        {candidates.map((s) => (
          <SessionRow
            key={s.id}
            session={s}
            checked={selected.has(s.id)}
            onToggle={() => onToggle(s.id)}
            disabled={disabled}
          />
        ))}
      </div>
    </div>
  );
}
