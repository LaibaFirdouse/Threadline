import { AlertTriangle, RefreshCw } from "lucide-react";
import Button from "./Button";

interface ErrorBannerProps {
  message: string;
  detail?: string;
  onRetry?: () => void;
  className?: string;
}

/** Prominent error surface with an optional retry action. */
export default function ErrorBanner({ message, detail, onRetry, className = "" }: ErrorBannerProps) {
  return (
    <div
      role="alert"
      className={`rounded-lg border border-danger/40 bg-danger/10 p-4 ${className}`}
    >
      <div className="flex items-start gap-3">
        <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0 text-danger" />
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium text-danger">{message}</p>
          {detail && <p className="mt-1 break-words font-mono text-xs text-fg-muted">{detail}</p>}
        </div>
        {onRetry && (
          <Button variant="danger" onClick={onRetry} icon={<RefreshCw className="h-4 w-4" />}>
            Retry
          </Button>
        )}
      </div>
    </div>
  );
}
