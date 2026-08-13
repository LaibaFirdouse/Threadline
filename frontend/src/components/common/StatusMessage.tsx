import type { ReactNode } from "react";
import { CheckCircle2, Info, XCircle } from "lucide-react";

type Kind = "info" | "success" | "error";

const styles: Record<Kind, string> = {
  info: "border-border-strong bg-surface-3 text-fg",
  success: "border-ok/40 bg-ok/10 text-ok",
  error: "border-danger/40 bg-danger/10 text-danger",
};

const icons: Record<Kind, ReactNode> = {
  info: <Info className="h-4 w-4 shrink-0" />,
  success: <CheckCircle2 className="h-4 w-4 shrink-0" />,
  error: <XCircle className="h-4 w-4 shrink-0" />,
};

interface StatusMessageProps {
  kind?: Kind;
  children: ReactNode;
  className?: string;
}

/** Inline result/status line for save/export feedback. */
export default function StatusMessage({ kind = "info", children, className = "" }: StatusMessageProps) {
  return (
    <div className={`flex items-start gap-2 rounded-md border px-3 py-2 text-sm ${styles[kind]} ${className}`}>
      {icons[kind]}
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  );
}
