import * as motion from "motion/react-m";
import type { CSSProperties } from "react";

import { EASE } from "../lib/motion";
import { cn } from "../lib/utils";

/** Mini columns: soft history, solid last value, dashed placeholder for the next period. */
export function MiniBars({
  values,
  labels,
  placeholder,
  className,
}: {
  values: number[];
  labels?: string[];
  placeholder?: string;
  className?: string;
}) {
  const max = Math.max(...values, 1);
  const cols = values.length + (placeholder ? 1 : 0);
  return (
    <div className={cn("flex flex-col gap-1", className)}>
      <div
        className="grid h-9 grid-cols-n items-end gap-1.5"
        style={{ "--cols": cols } as CSSProperties}
      >
        {values.map((v, i) => {
          const last = i === values.length - 1;
          return (
            <motion.span
              key={labels?.[i] ?? String(i)}
              className={cn("block rounded-xs", last ? "bg-primary" : "bg-primary/20")}
              initial={{ height: 0 }}
              animate={{ height: `${String(Math.max(12, (v / max) * 100))}%` }}
              transition={{ duration: 0.6, delay: i * 0.05, ease: EASE }}
            />
          );
        })}
        {placeholder && (
          <span className="block h-full rounded-xs border border-dashed border-border-strong" />
        )}
      </div>
      {labels && (
        <div
          className="grid grid-cols-n gap-1.5 text-center text-xs text-faint-foreground"
          style={{ "--cols": cols } as CSSProperties}
        >
          {labels.map((l) => (
            <span key={l} className="truncate">
              {l}
            </span>
          ))}
          {placeholder && <span className="truncate">{placeholder}</span>}
        </div>
      )}
    </div>
  );
}
