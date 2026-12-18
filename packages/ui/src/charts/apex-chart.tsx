import type { ApexOptions } from "apexcharts";
import { lazy, Suspense, useMemo } from "react";

import { ChartFrame } from "./chart-frame";
import { ChartSkeleton } from "./chart-skeleton";
import { type ChartColors, useChartColors } from "./use-chart-colors";

const LazyReactApexChart = lazy(async () => {
  // @ts-expect-error apexcharts/features/dumbbell is pure ESM JS without shipped .d.ts declarations
  await import("apexcharts/features/dumbbell");
  const mod = await import("react-apexcharts");
  return { default: mod.default };
});

type ApexType = "bar" | "boxPlot" | "treemap" | "heatmap" | "rangeBar";

/**
 * Lazy-loaded ApexCharts wrapper on the Cendekia look: no toolbar, app font, dashed grid, faint axis labels,
 * and theme-resolved tooltip. Never enters the initial JS bundle.
 */
export function ApexChart({
  type,
  series,
  options,
  height = 260,
}: {
  type: ApexType;
  series: ApexOptions["series"];
  options: (c: ChartColors) => ApexOptions;
  height?: number;
}) {
  const c = useChartColors();
  const fallback = useMemo(() => <ChartSkeleton height={height} />, [height]);
  const own = options(c);
  const base: ApexOptions = {
    chart: {
      type,
      fontFamily: c.font,
      toolbar: { show: false },
      zoom: { enabled: false },
      background: "transparent",
      parentHeightOffset: 0,
      animations: { enabled: true, speed: 500 },
    },
    theme: { mode: c.dark ? "dark" : "light" },
    grid: {
      borderColor: c.grid,
      strokeDashArray: 4,
      padding: { left: 4, right: 8, top: -8, bottom: 0 },
    },
    dataLabels: { enabled: false },
    legend: { show: false },
    states: { hover: { filter: { type: "darken" } }, active: { filter: { type: "none" } } },
    tooltip: {
      theme: c.dark ? "dark" : "light",
      style: { fontSize: "12px", fontFamily: c.font },
    },
    xaxis: {
      labels: { style: { colors: c.faint, fontSize: "12px" } },
      axisBorder: { show: false },
      axisTicks: { show: false },
    },
    yaxis: { labels: { style: { colors: c.muted, fontSize: "12px" } } },
  };
  type YAxisConfig = { labels?: Record<string, unknown> } & Record<string, unknown>;
  const baseY = base.yaxis as YAxisConfig;
  const ownY = own.yaxis as YAxisConfig | undefined;
  const merged: ApexOptions = {
    ...base,
    ...own,
    chart: { ...base.chart, ...own.chart, type },
    grid: { ...base.grid, ...own.grid },
    tooltip: { ...base.tooltip, ...own.tooltip },
    xaxis: { ...base.xaxis, ...own.xaxis, labels: { ...base.xaxis?.labels, ...own.xaxis?.labels } },
    yaxis: Array.isArray(own.yaxis)
      ? own.yaxis
      : { ...baseY, ...ownY, labels: { ...baseY.labels, ...ownY?.labels } },
  };

  return (
    <Suspense fallback={fallback}>
      <ChartFrame height={height}>
        <LazyReactApexChart
          key={c.dark ? "dark" : "light"}
          type={type}
          series={series}
          options={merged}
          width="100%"
          height="100%"
        />
      </ChartFrame>
    </Suspense>
  );
}
