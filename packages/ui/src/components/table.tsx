import type { ReactNode } from "react";

import { scrollStop } from "../lib/scroll-stop";
import { cn } from "../lib/utils";

export type Column = { key?: string; label: ReactNode; align?: "right"; className?: string };

/**
 * One table look for every list (DESIGN.md "Table"): inset rounded header bar, hairline rows, numbers right-aligned.
 * Rows are plain `<tr>` children; cells take `Cell`.
 */
export function Table({
  columns,
  children,
  minWidth = "min-w-2xl",
  caption,
}: {
  columns: Column[];
  children: ReactNode;
  minWidth?: string;
  caption?: string;
}) {
  return (
    <div
      ref={scrollStop}
      className="overflow-x-auto px-1.5 pb-1.5 outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
    >
      <table className={cn("w-full border-separate border-spacing-0 text-sm", minWidth)}>
        {caption && <caption className="sr-only">{caption}</caption>}
        <thead>
          <tr className="text-left text-xs text-muted-foreground [&>th]:border-b [&>th]:px-3 [&>th]:py-2 [&>th]:font-medium">
            {columns.map((c, index) => (
              <th
                key={c.key ?? (typeof c.label === "string" ? c.label : String(index))}
                scope="col"
                className={cn(c.align === "right" && "text-right", c.className)}
              >
                {c.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="[&>tr:hover>td]:bg-subtle [&>tr>td]:px-3 [&>tr>td]:py-3 [&>tr>td]:transition-colors [&>tr>td:first-child]:rounded-l-lg [&>tr>td:last-child]:rounded-r-lg">
          {children}
        </tbody>
      </table>
    </div>
  );
}

/** A table cell. `strong` for the row's name or total, `muted` for secondary facts, `warn` for a figure that needs a look. */
export function Cell({
  children,
  align,
  muted,
  strong,
  warn,
}: {
  children: ReactNode;
  align?: "right";
  muted?: boolean;
  strong?: boolean;
  warn?: boolean;
}) {
  return (
    <td
      className={cn(
        align === "right" && "text-right tabular",
        muted && "text-muted-foreground",
        (strong || warn) && "font-medium",
        warn && "text-warning-ink",
      )}
    >
      {children}
    </td>
  );
}
