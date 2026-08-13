import { useState } from "react";
import { FolderOpen } from "lucide-react";
import Button from "../common/Button";
import { ApiError } from "../../api/client";

interface RepositoryPickerProps {
  value: string;
  onChange: (path: string) => void;
  onInspect: () => void;
  loading: boolean;
  error?: string | null;
}

/**
 * Repository path input with a native directory picker.
 *
 * In Electron, Browse uses `dialog.showOpenDialog` via the preload bridge so
 * the result is always an absolute filesystem path. Sandboxed Chromium no
 * longer exposes `File.path` on `<input webkitdirectory>`, which previously
 * caused relative folder names (e.g. "threadline-source-demo") to be sent and
 * then resolved against the backend process cwd.
 *
 * Outside Electron the user pastes the absolute path manually.
 */
export default function RepositoryPicker({
  value,
  onChange,
  onInspect,
  loading,
  error,
}: RepositoryPickerProps) {
  const [browseError, setBrowseError] = useState<string | null>(null);

  const pickDirectory = async () => {
    setBrowseError(null);
    const bridge = window.threadline;
    if (!bridge?.pickDirectory) {
      setBrowseError(
        "Browse needs the Electron shell (native dialog). Paste an absolute path instead, e.g. /home/you/project."
      );
      return;
    }
    try {
      const result = await bridge.pickDirectory();
      if (result.canceled || !result.path) return;
      onChange(result.path);
    } catch (err) {
      setBrowseError(err instanceof Error ? err.message : "Could not open the directory picker.");
    }
  };

  const displayError = error || browseError;

  return (
    <div>
      <label className="label" htmlFor="repo-path">
        Repository path
      </label>
      <div className="flex flex-col gap-2 sm:flex-row">
        <input
          id="repo-path"
          className="input font-mono"
          placeholder="/absolute/path/to/repository"
          value={value}
          onChange={(e) => {
            setBrowseError(null);
            onChange(e.target.value);
          }}
          onKeyDown={(e) => {
            if (e.key === "Enter") onInspect();
          }}
          spellCheck={false}
        />
        <div className="flex gap-2">
          <Button variant="secondary" onClick={() => void pickDirectory()} icon={<FolderOpen className="h-4 w-4" />}>
            Browse…
          </Button>
          <Button variant="primary" onClick={onInspect} loading={loading}>
            Inspect repository
          </Button>
        </div>
      </div>
      {displayError && <p className="mt-2 text-xs text-danger">{displayError}</p>}
    </div>
  );
}

/** Human-readable message for inspect failures. */
export function inspectErrorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message;
  return err instanceof Error ? err.message : "Inspection failed.";
}
