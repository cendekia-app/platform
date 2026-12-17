import { type ComponentProps, lazy, Suspense, useMemo } from "react";

import { ChartSkeleton } from "./chart-skeleton";

const Chart = lazy(() => import("./bar-compare-chart").then((m) => ({ default: m.BarCompare })));

/** Lazy-loaded column comparison chart; preserves height with a skeleton before the chart bundle loads. */
export function BarCompare(props: ComponentProps<typeof Chart>) {
  const height = props.height ?? 260;
  const fallback = useMemo(() => <ChartSkeleton height={height} />, [height]);
  return (
    <Suspense fallback={fallback}>
      <Chart {...props} />
    </Suspense>
  );
}
