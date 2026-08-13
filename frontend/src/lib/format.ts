/**
 * Small formatting helpers shared across screens.
 */

/** Format a ms-epoch timestamp as a compact local date/time. */
export function formatTimestamp(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) return "—";
  return new Date(ms).toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

/** Compact ISO timestamp (e.g. 2026-08-13T14:30). */
export function formatIsoShort(iso: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

/** Human-friendly duration, e.g. "3h 12m". */
export function formatDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms < 0) return "—";
  const seconds = Math.round(ms / 1000);
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m`;
  const hours = Math.floor(minutes / 60);
  const remMinutes = minutes % 60;
  return `${hours}h ${remMinutes}m`;
}

/**
 * Describe the span covered by a list of ms-epoch timestamps, e.g.
 * "Aug 12 – Aug 13, 2026" or "1 session · Aug 12, 2026".
 */
export function formatTimeRange(timestamps: number[]): string {
  const valid = timestamps.filter((t) => Number.isFinite(t) && t > 0);
  if (valid.length === 0) return "no timestamps";
  const min = Math.min(...valid);
  const max = Math.max(...valid);
  if (min === max) return formatTimestamp(min);
  const from = new Date(min);
  const to = new Date(max);
  const fmt = (d: Date) =>
    d.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" });
  return `${fmt(from)} – ${fmt(to)}`;
}

/** Short repository name derived from a filesystem path. */
export function repoNameFromPath(p: string): string {
  if (!p) return "Unknown repository";
  const clean = p.replace(/\/+$/, "");
  const parts = clean.split(/[\\/]/);
  return parts[parts.length - 1] || clean;
}

/** Truncate long ids for display, keeping the head and tail. */
export function truncateId(id: string, head = 10, tail = 4): string {
  if (!id) return "";
  if (id.length <= head + tail + 1) return id;
  return `${id.slice(0, head)}…${id.slice(-tail)}`;
}
