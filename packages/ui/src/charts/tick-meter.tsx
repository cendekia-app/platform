import * as motion from "motion/react-m";

import { cn } from "../lib/utils";

/** Tick meter: thin vertical ticks, the first `value`% filled. */
export function TickMeter({
  value,
  ticks = 36,
  tone = "bg-primary",
  className,
}: {
  value: number;
  ticks?: number;
  tone?: string;
  className?: string;
}) {
  const clamped = Math.max(0, Math.min(100, value));
  const on = Math.round((clamped / 100) * ticks);
  return (
    <div className={cn("flex h-7 items-stretch justify-between gap-0.5", className)} aria-hidden>
      {Array.from({ length: ticks }, (_, i) => (
        <motion.span
          key={i}
          className={cn("w-0.75 rounded-full", i < on ? tone : "bg-chart-bar")}
          initial={{ scaleY: 0.3, opacity: 0 }}
          animate={{ scaleY: 1, opacity: 1 }}
          transition={{ duration: 0.3, delay: i * 0.012 }}
        />
      ))}
    </div>
  );
}
