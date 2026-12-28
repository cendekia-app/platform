import type { ReactNode } from "react";

/** The main cell of a row: what it is, and one quiet line that places it. */
export function TwoLine({ title, note }: { title: ReactNode; note?: ReactNode }) {
  return (
    <span className="grid min-w-0">
      <span className="truncate">{title}</span>
      {note && <span className="truncate text-xs font-normal text-muted-foreground">{note}</span>}
    </span>
  );
}
