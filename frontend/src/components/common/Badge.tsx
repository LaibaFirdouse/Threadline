import type { ReactNode } from "react";

type Tone = "high" | "medium" | "low" | "neutral" | "ok" | "warn" | "danger" | "cyan" | "violet";

const toneClass: Record<Tone, string> = {
  high: "border-conf-high/40 bg-conf-high/10 text-conf-high",
  medium: "border-conf-med/40 bg-conf-med/10 text-conf-med",
  low: "border-conf-low/40 bg-conf-low/10 text-conf-low",
  neutral: "border-border-strong bg-surface-3 text-fg-muted",
  ok: "border-ok/40 bg-ok/10 text-ok",
  warn: "border-warn/40 bg-warn/10 text-warn",
  danger: "border-danger/40 bg-danger/10 text-danger",
  cyan: "border-cyan/40 bg-cyan/10 text-cyan",
  violet: "border-violet/40 bg-violet/10 text-violet",
};

interface BadgeProps {
  tone?: Tone;
  children: ReactNode;
  title?: string;
  className?: string;
}

/** Small colored pill used for confidence / status / kind / labels. */
export default function Badge({ tone = "neutral", children, title, className = "" }: BadgeProps) {
  return (
    <span className={`chip ${toneClass[tone]} ${className}`} title={title}>
      {children}
    </span>
  );
}
