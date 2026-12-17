import * as motion from "motion/react-m";

import { EASE } from "../lib/motion";
import { cn } from "../lib/utils";

export type Segment = { key: string; value: number; className: string };

/** Trackline segmented bar: proportional rounded segments separated by a 2px surface gap. */
export function SegmentBar({
  segments,
  className,
  size = "md",
}: {
  segments: Segment[];
  className?: string;
  size?: "sm" | "md" | "lg";
}) {
  const total = segments.reduce((s, x) => s + x.value, 0) || 1;
  const heightClass = size === "lg" ? "h-7" : size === "md" ? "h-2.5" : "h-1.5";
  return (
    <div className={cn("flex w-full gap-0.5", heightClass, className)}>
      {segments
        .filter((s) => s.value > 0)
        .map((s, i) => (
          <motion.span
            key={s.key}
            className={cn(
              "block h-full basis-0 rounded-xs first:rounded-l-full last:rounded-r-full",
              size === "lg" && "rounded-sm first:rounded-l-lg last:rounded-r-lg",
              s.className,
            )}
            initial={{ flexGrow: 0.0001, opacity: 0 }}
            animate={{ flexGrow: s.value / total, opacity: 1 }}
            transition={{ duration: 0.8, delay: i * 0.06, ease: EASE }}
          />
        ))}
    </div>
  );
}
