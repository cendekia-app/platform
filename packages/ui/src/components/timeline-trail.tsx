import type { ReactNode } from "react";

import { cn } from "../lib/utils";

export type TrailEntry = {
  key: string;
  who: ReactNode;
  what: ReactNode;
  when: ReactNode;
  note?: ReactNode;
  tone?: "default" | "success" | "warning" | "danger";
};

const DOT = {
  default: "bg-faint-foreground",
  success: "bg-success",
  warning: "bg-warning",
  danger: "bg-destructive",
} as const;

/** Audit trail: who did what and when, newest first. Each entry is a dot on a hairline, the note in a quiet inset. */
export function Trail({ entries, className }: { entries: TrailEntry[]; className?: string }) {
  return (
    <ol className={cn("flex flex-col", className)}>
      {entries.map((e, i) => (
        <li key={e.key} className="relative flex gap-3 pb-4 last:pb-0">
          {i < entries.length - 1 && (
            <span aria-hidden className="absolute top-4 bottom-0 left-1.25 w-px bg-border" />
          )}
          <span
            aria-hidden
            className={cn(
              "mt-1.5 size-2.5 shrink-0 rounded-full ring-4 ring-card",
              DOT[e.tone ?? "default"],
            )}
          />
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-baseline gap-x-1.5 text-sm">
              <span className="font-medium">{e.who}</span>
              <span className="text-muted-foreground">{e.what}</span>
              <span className="ml-auto text-xs text-faint-foreground tabular">{e.when}</span>
            </div>
            {e.note && (
              <p className="mt-1.5 rounded-md bg-subtle px-3 py-2 text-sm text-muted-foreground">
                {e.note}
              </p>
            )}
          </div>
        </li>
      ))}
    </ol>
  );
}
