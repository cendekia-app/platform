import { lazy, Suspense, useMemo } from "react";

import { ChartSkeleton } from "./chart-skeleton";
import type { StackColumnsProps } from "./stack-columns-chart";

const Chart = lazy(() =>
  import("./stack-columns-chart").then((m) => ({ default: m.StackColumns })),
);

/**
 * Loads the charting library on first use, so a page paints its figures and text before the chart code arrives.
 * The placeholder keeps the chart's height, so nothing moves when the chart replaces it.
 */
export function StackColumns(props: StackColumnsProps) {
  const legend = props.legend === false ? 0 : 36;
  const height = (props.height ?? 260) + legend;
  const fallback = useMemo(() => <ChartSkeleton height={height} />, [height]);
  return (
    <Suspense fallback={fallback}>
      <Chart {...props} />
    </Suspense>
  );
}
