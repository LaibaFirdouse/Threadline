import { useRef } from "react";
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
 * Repository path input with a native directory picker (Electron provides
 * `File.path`; in a plain browser the user pastes the absolute path).
 */
export default function RepositoryPicker({
  value,
  onChange,
  onInspect,
  loading,
  error,
}: RepositoryPickerProps) {
  const inputRef = useRef<HTMLInputElement>(null);

  const pickDirectory = () => {
    inputRef.current?.click();
  };

  const onFiles = (files: FileList | null) => {
    const first = files?.[0];
    if (!first) return;
    // Electron exposes the absolute path on File; fall back to the directory
    // name so the user can complete the absolute path manually.
    const absolute = (first as File & { path?: string }).path;
    const rel = first.webkitRelativePath?.split("/")[0];
    onChange(absolute || rel || "");
  };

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
          onChange={(e) => onChange(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") onInspect();
          }}
          spellCheck={false}
        />
        <input
          ref={inputRef}
          type="file"
          className="hidden"
          // @ts-expect-error webkitdirectory is non-standard but supported by Chromium/Electron
          webkitdirectory=""
          onChange={(e) => onFiles(e.target.files)}
        />
        <div className="flex gap-2">
          <Button variant="secondary" onClick={pickDirectory} icon={<FolderOpen className="h-4 w-4" />}>
            Browse…
          </Button>
          <Button variant="primary" onClick={onInspect} loading={loading}>
            Inspect repository
          </Button>
        </div>
      </div>
      {error && <p className="mt-2 text-xs text-danger">{error}</p>}
    </div>
  );
}

/** Human-readable message for inspect failures. */
export function inspectErrorMessage(err: unknown): string {
  if (err instanceof ApiError) return err.message;
  return err instanceof Error ? err.message : "Inspection failed.";
}
