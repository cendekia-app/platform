import { cn } from "@cendekia/ui/lib/utils";

import { SparklesMini } from "./heroicons";

/**
 * The assistant's sparkle, filled with the Cendekia gradient (`ai-spark`). The gradient it points at is drawn once by
 * `AiSparkGradient`, which the header renders.
 */
export function AiSparkle({ className }: { className?: string }) {
  return <SparklesMini className={cn("ai-spark", className)} />;
}

/** The gradient every `ai-spark` glyph fills with; drawn once, invisibly. */
export function AiSparkGradient() {
  return (
    <svg width="0" height="0" className="absolute" aria-hidden>
      <defs>
        <linearGradient id="ai-spark" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" className="stop-ai-1" />
          <stop offset="0.55" className="stop-ai-2" />
          <stop offset="1" className="stop-ai-4" />
        </linearGradient>
      </defs>
    </svg>
  );
}
