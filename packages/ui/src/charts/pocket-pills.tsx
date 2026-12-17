import * as motion from "motion/react-m";

import { EASE } from "../lib/motion";
import { cn } from "../lib/utils";

/** Breakdown pills: proportional soft capsules with a solid lead edge. */
export function PocketPills({
  items,
}: {
  items: { key: string; value: number; soft: string; solid: string }[];
}) {
  const total = items.reduce((s, i) => s + i.value, 0) || 1;
  return (
    <div className="flex gap-1.5">
      {items.map((p, i) => (
        <motion.div
          key={p.key}
          className={cn("relative h-8 min-w-6 basis-0 overflow-hidden rounded-full", p.soft)}
          initial={{ flexGrow: 0.001 }}
          animate={{ flexGrow: p.value / total }}
          transition={{ duration: 0.9, delay: i * 0.08, ease: EASE }}
        >
          <span className={cn("absolute inset-y-0 left-0 w-1 rounded-full", p.solid)} />
        </motion.div>
      ))}
    </div>
  );
}
