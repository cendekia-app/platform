import type { ReactNode } from "react";

/** The main cell of a row: what it is, and a quiet note that places it. A note may be a sentence, so it wraps. */
export function TwoLine({ title, note }: { title: ReactNode; note?: ReactNode }) {
  return (
    <span className="grid min-w-0">
      <span className="truncate">{title}</span>
      {note && (
        <span className="text-xs font-normal text-pretty wrap-anywhere text-muted-foreground">
          {note}
        </span>
      )}
    </span>
  );
}
