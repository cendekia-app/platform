import { lazy, Suspense, useMemo } from "react";

import { ChartSkeleton } from "./chart-skeleton";
import type { SegmentRingProps } from "./segment-ring-chart";

export type { Slice } from "./segment-ring-chart";

const Chart = lazy(() => import("./segment-ring-chart").then((m) => ({ default: m.SegmentRing })));

/**
 * Loads the charting library on first use, so a page paints its figures and text before the chart code arrives.
 * The placeholder keeps the ring's height, so nothing moves when the chart replaces it.
 */
export function SegmentRing(props: SegmentRingProps) {
  const height = props.height ?? 220;
  const fallback = useMemo(() => <ChartSkeleton height={height} round />, [height]);
  return (
    <Suspense fallback={fallback}>
      <Chart {...props} />
    </Suspense>
  );
}
