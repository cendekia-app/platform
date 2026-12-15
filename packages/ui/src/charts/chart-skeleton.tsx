import type { CSSProperties } from "react";

import { cn } from "../lib/utils";

/** Placeholder at a chart's exact height while its code loads: a quiet shimmer on the card's inset tone. */
export function ChartSkeleton({ height, round }: { height: number; round?: boolean }) {
  return (
    <div
      aria-hidden
      className="flex min-h-(--h) min-w-0 flex-1 items-center justify-center"
      style={{ "--h": `${height}px` } as CSSProperties}
    >
      <div
        className={cn(
          "animate-shimmer bg-shimmer",
          round ? "size-40 rounded-full" : "size-full min-h-(--h) rounded-xl",
        )}
      />
    </div>
  );
}
