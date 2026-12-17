import type { ReactNode } from "react";

import { cn } from "../lib/utils";

export type ApprovalParty = {
  role: string;
  name: ReactNode;
  when?: ReactNode;
  state: "done" | "waiting" | "rejected";
};

const STATE = {
  done: { dot: "bg-success", word: "Selesai" },
  waiting: { dot: "bg-warning", word: "Menunggu" },
  rejected: { dot: "bg-destructive", word: "Ditolak" },
} as const;

/**
 * Maker-checker block: who proposed, who decides, their notes, and the decision buttons when the viewer is the
 * checker. The proposer can never be the checker; the caller passes `actions` only to someone allowed to decide.
 */
export function ApprovalBlock({
  parties,
  note,
  actions,
  className,
}: {
  parties: ApprovalParty[];
  note?: ReactNode;
  actions?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cn("flex flex-col gap-3 rounded-lg bg-subtle p-3", className)}>
      <ol className="flex flex-col gap-2">
        {parties.map((p) => (
          <li key={p.role} className="flex items-center gap-3 text-sm">
            <span aria-hidden className={cn("size-2 shrink-0 rounded-full", STATE[p.state].dot)} />
            <span className="w-20 shrink-0 text-muted-foreground">{p.role}</span>
            <span className="min-w-0 flex-1 truncate font-medium">{p.name}</span>
            <span className="text-xs text-faint-foreground tabular">
              {p.when ?? STATE[p.state].word}
            </span>
          </li>
        ))}
      </ol>
      {note && (
        <p className="rounded-md bg-card px-3 py-2 text-sm text-muted-foreground ring-hairline">
          {note}
        </p>
      )}
      {actions && <div className="flex flex-wrap justify-end gap-2">{actions}</div>}
    </div>
  );
}
