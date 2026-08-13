import { FolderGit2, GitBranch, GitCommitHorizontal } from "lucide-react";
import Badge from "../common/Badge";
import type { GitInfo, Repository } from "../../types";
import { repoNameFromPath } from "../../lib/format";

interface GitInfoPanelProps {
  repository: Repository;
  git: GitInfo;
}

/**
 * Repository identity + detected Git info shown after a successful inspect.
 * The frozen inspect contract returns `git: { branch, head }`.
 */
export default function GitInfoPanel({ repository, git }: GitInfoPanelProps) {
  return (
    <div className="rounded-lg border border-border bg-surface-2 p-4">
      <div className="flex flex-wrap items-center gap-2">
        <FolderGit2 className="h-4 w-4 text-accent" />
        <span className="text-sm font-semibold text-fg">
          {repoNameFromPath(repository.path)}
        </span>
        {repository.vcs && <Badge tone="neutral">{repository.vcs}</Badge>}
      </div>
      <dl className="mt-3 grid gap-x-6 gap-y-2 text-xs sm:grid-cols-2">
        <div className="flex items-center gap-2">
          <dt className="text-fg-faint">path</dt>
          <dd className="truncate font-mono text-fg-muted" title={repository.path}>
            {repository.path}
          </dd>
        </div>
        <div className="flex items-center gap-2">
          <dt className="text-fg-faint">worktree</dt>
          <dd className="truncate font-mono text-fg-muted" title={repository.worktree}>
            {repository.worktree}
          </dd>
        </div>
        <div className="flex items-center gap-2">
          <GitBranch className="h-3.5 w-3.5 text-fg-faint" />
          <dt className="text-fg-faint">branch</dt>
          <dd className="font-mono text-fg-muted">{git.branch || "—"}</dd>
        </div>
        <div className="flex items-center gap-2">
          <GitCommitHorizontal className="h-3.5 w-3.5 text-fg-faint" />
          <dt className="text-fg-faint">head</dt>
          <dd className="truncate font-mono text-fg-muted" title={git.head}>
            {git.head || "—"}
          </dd>
        </div>
      </dl>
    </div>
  );
}
