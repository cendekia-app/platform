import { lazy, Suspense, useMemo } from "react";

import type { AreaTrendProps } from "./area-trend-chart";
import { ChartSkeleton } from "./chart-skeleton";

export type { AreaSeries } from "./area-trend-chart";

const Chart = lazy(() => import("./area-trend-chart").then((m) => ({ default: m.AreaTrend })));

/**
 * Loads the charting library on first use, so a page paints its figures and text before the chart code arrives.
 * The placeholder keeps the chart's height, so nothing moves when the chart replaces it.
 */
export function AreaTrend(props: AreaTrendProps) {
  const height = props.height ?? 260;
  const fallback = useMemo(() => <ChartSkeleton height={height} />, [height]);
  return (
    <Suspense fallback={fallback}>
      <Chart {...props} />
    </Suspense>
  );
}
