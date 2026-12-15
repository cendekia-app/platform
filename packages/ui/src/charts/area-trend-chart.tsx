import { formatCompact } from "@cendekia/i18n";
import { useId } from "react";
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import { ChartFrame } from "./chart-frame";
import { ChartTooltip } from "./chart-tooltip";
import { type ChartTone, useChartColors } from "./use-chart-colors";

export type AreaSeries = { key: string; name: string; tone: ChartTone };

export type AreaTrendProps = {
  data: object[];
  series: AreaSeries[];
  height?: number;
  format: (v: number) => string;
  yFormat?: (v: number) => string;
  /** false lets the axis start near the data, for slow-moving figures such as attendance or balances. */
  fromZero?: boolean;
};

/**
 * Line comparison. The last series leads: a solid line over a soft wash that fades downwards. A comparison series is
 * a dashed line without a fill in the warm tone, so the chart still reads in black and white.
 */
export function AreaTrend({
  data,
  series,
  height = 260,
  format,
  yFormat = formatCompact,
  fromZero = true,
}: AreaTrendProps) {
  const c = useChartColors();
  // Two charts on one page must not share gradient ids, or the second paints with the first one's wash.
  const fade = `fade-${useId().replaceAll(":", "")}`;
  const lead = series.at(-1)?.key;
  const toneOf = (s: AreaSeries): ChartTone => (s.key === lead ? s.tone : "warm");
  const names = Object.fromEntries(series.map((s) => [s.key, s.name]));
  return (
    <ChartFrame height={height}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data} margin={{ top: 12, right: 16, left: 0, bottom: 0 }}>
          <defs>
            {series.map((s) => (
              <linearGradient key={s.key} id={`${fade}-${s.key}`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor={c[toneOf(s)]} stopOpacity={0.2} />
                <stop offset="100%" stopColor={c[toneOf(s)]} stopOpacity={0} />
              </linearGradient>
            ))}
          </defs>
          <CartesianGrid vertical={false} stroke={c.grid} strokeDasharray="3 5" />
          <XAxis
            dataKey="label"
            tickLine={false}
            axisLine={false}
            tick={{ fill: c.faint, fontSize: 12 }}
            interval={Math.max(0, Math.ceil(data.length / 8) - 1)}
            dy={6}
          />
          <YAxis
            tickLine={false}
            axisLine={false}
            width={56}
            tick={{ fill: c.faint, fontSize: 12 }}
            tickFormatter={yFormat}
            domain={fromZero ? [0, "auto"] : ["auto", "auto"]}
          />
          <Tooltip
            cursor={{ stroke: c.ink, strokeWidth: 1, strokeDasharray: "3 3" }}
            content={(p) => (
              <ChartTooltip
                active={p.active}
                payload={p.payload}
                label={p.label}
                format={format}
                names={names}
              />
            )}
          />
          {series.map((s) => {
            const isLead = s.key === lead;
            return (
              <Area
                key={s.key}
                type="monotone"
                dataKey={s.key}
                stroke={c[toneOf(s)]}
                strokeWidth={isLead ? 2.5 : 1.75}
                strokeDasharray={isLead ? undefined : "5 4"}
                fill={isLead ? `url(#${fade}-${s.key})` : "none"}
                animationDuration={600}
                activeDot={{ r: 5, strokeWidth: 2.5, stroke: c[toneOf(s)], fill: c.card }}
              />
            );
          })}
        </AreaChart>
      </ResponsiveContainer>
    </ChartFrame>
  );
}
