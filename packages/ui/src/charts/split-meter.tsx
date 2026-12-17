import type { CSSProperties } from "react";

import { cn } from "../lib/utils";

/** Thin multi-part meter relative to a shared max. */
export function SplitMeter({
  parts,
  max,
  className,
}: {
  parts: { key?: string; value: number; className: string }[];
  max: number;
  className?: string;
}) {
  const safeMax = max > 0 ? max : 1;
  return (
    <div className={cn("flex h-1.5 gap-0.5 overflow-hidden rounded-full bg-muted", className)}>
      {parts.map((p, i) => (
        <span
          key={p.key ?? `${p.className}-${String(i)}`}
          className={cn("h-full w-(--pct) rounded-full", p.className)}
          style={{ "--pct": `${String(Math.max(0, (p.value / safeMax) * 100))}%` } as CSSProperties}
        />
      ))}
    </div>
  );
}
