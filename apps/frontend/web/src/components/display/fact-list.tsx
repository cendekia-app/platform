import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

export type Fact = { label: string; value: ReactNode; strong?: boolean };

/** Label on the left, value on the right, so amounts line up; a tight row wraps the label before the amount. */
export function Facts({ items, className }: { items: Fact[]; className?: string }) {
  return (
    <dl className={cn("flex flex-col divide-y text-sm", className)}>
      {items.map(({ label, value, strong }) => (
        <div key={label} className="flex items-baseline justify-between gap-4 py-2.5">
          <dt className="min-w-24 shrink-[99] text-muted-foreground">{label}</dt>
          <dd
            className={cn(
              "min-w-0 text-right wrap-anywhere tabular",
              strong ? "text-base font-semibold" : "font-medium",
            )}
          >
            {value}
          </dd>
        </div>
      ))}
    </dl>
  );
}
