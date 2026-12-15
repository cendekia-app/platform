import type { ReactNode } from "react";

/** A row of small grey tags for a row's facts ("SD", "641 murid"); facts the source does not know are left out. */
export function FactTags({ items }: { items: (ReactNode | undefined)[] }) {
  const shown = items.filter((item) => item !== undefined && item !== "");
  if (shown.length === 0) return null;
  return (
    <span className="mt-0.5 flex min-w-0 flex-wrap items-center gap-1">
      {shown.map((item, i) => (
        <span
          // The facts are a fixed list in a fixed order, so their place names them.
          // oxlint-disable-next-line react/no-array-index-key
          key={i}
          className="inline-flex h-5 shrink-0 items-center gap-1 rounded-chip bg-muted px-1.5 text-xs leading-none whitespace-nowrap text-muted-foreground tabular-nums"
        >
          {item}
        </span>
      ))}
    </span>
  );
}
