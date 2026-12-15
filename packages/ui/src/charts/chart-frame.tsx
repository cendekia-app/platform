import type { CSSProperties, ReactNode } from "react";

/**
 * Box a chart draws into. It is never shorter than `height`, and inside a flex column (a card body, a chart card) it
 * grows to the space left, so a chart in a card stretched by its row neighbour fills the card instead of leaving a
 * blank band under the plot. The chart library measures the absolutely positioned inner box.
 */
export function ChartFrame({ height, children }: { height: number; children: ReactNode }) {
  return (
    <div
      className="relative min-h-(--h) min-w-0 flex-1"
      style={{ "--h": `${height}px` } as CSSProperties}
    >
      <div className="absolute inset-0">{children}</div>
    </div>
  );
}
