import { useId, useState } from "react";
import {
  Bar,
  CartesianGrid,
  Cell,
  ComposedChart,
  LabelList,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
} from "recharts";

import { ChartFrame } from "./chart-frame";
import { ChartTooltip } from "./chart-tooltip";
import { type ChartTone, useChartColors } from "./use-chart-colors";

type LabelEntry = {
  x?: number | string;
  y?: number | string;
  width?: number | string;
  value?: unknown;
  index?: number;
};

function renderBarLabel(
  entry: LabelEntry,
  active: number,
  fmt: (v: number) => string,
  mutedColor: string,
) {
  const cx = Number(entry.x ?? 0) + Number(entry.width ?? 0) / 2;
  const topY = Number(entry.y ?? 0);
  const text = fmt(Number(entry.value));
  if (entry.index !== active) {
    return (
      <text
        x={cx}
        y={topY - 8}
        textAnchor="middle"
        fill={mutedColor}
        fontSize={12}
        className="pointer-events-none tabular"
      >
        {text}
      </text>
    );
  }
  const w = Math.max(44, text.length * 7.2 + 16);
  const top = topY - 32;
  return (
    <g className="pointer-events-none">
      <rect x={cx - w / 2} y={top} width={w} height={22} rx={6} fill="var(--ink)" />
      <path
        d={`M${String(cx - 4)} ${String(top + 22)} L${String(cx)} ${String(top + 26)} L${String(cx + 4)} ${String(top + 22)} Z`}
        fill="var(--ink)"
      />
      <text
        x={cx}
        y={top + 15}
        textAnchor="middle"
        fill="var(--ink-foreground)"
        fontSize={12}
        fontWeight={600}
        className="tabular"
      >
        {text}
      </text>
    </g>
  );
}

function BarCompareDefs({
  id,
  activeColor,
  restColor,
}: {
  id: string;
  activeColor: string;
  restColor: string;
}) {
  return (
    <defs>
      <linearGradient id={`on-${id}`} x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor={activeColor} stopOpacity={0.78} />
        <stop offset="100%" stopColor={activeColor} stopOpacity={1} />
      </linearGradient>
      <linearGradient id={`off-${id}`} x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor={restColor} stopOpacity={1} />
        <stop offset="100%" stopColor={restColor} stopOpacity={0.7} />
      </linearGradient>
    </defs>
  );
}

function barCompareGeometry(few: boolean) {
  return {
    topMargin: few ? 36 : 12,
    barCategoryGap: few ? "22%" : "24%",
    radius: few ? 10 : 999,
    trackRadius: few ? 12 : 999,
    maxBarSize: few ? 52 : 14,
  };
}

/**
 * Columns on a quiet dashed grid. Every column is a soft pale gradient; the focused one (hover, or the latest) takes
 * the tone as a top-lit gradient and carries its value on a small ink tag; an optional comparison series is a dashed
 * warm line.
 */
export function BarCompare({
  data,
  current,
  prior,
  tone = "blue",
  height = 260,
  names,
  format = String,
  labelFormat,
}: {
  data: object[];
  current: string;
  prior?: string;
  tone?: ChartTone;
  height?: number;
  names?: Record<string, string>;
  format?: (v: number) => string;
  /** Short label for the value tag above the focused column. */
  labelFormat?: (v: number) => string;
}) {
  const few = data.length <= 8;
  const geom = barCompareGeometry(few);
  const c = useChartColors();
  const id = useId().replace(/:/g, "");
  const [focus, setFocus] = useState<number | null>(null);
  const active = focus ?? Math.max(0, data.length - 1);
  const fmt = labelFormat ?? format;
  const tooltipContent = few
    ? () => null
    : (p: { active?: boolean; payload?: readonly unknown[]; label?: unknown }) => (
        <ChartTooltip
          active={p.active}
          payload={p.payload as never}
          label={p.label as never}
          names={names}
          format={format}
        />
      );

  return (
    <ChartFrame height={height}>
      <ResponsiveContainer width="100%" height="100%">
        <ComposedChart
          data={data}
          margin={{ top: geom.topMargin, right: 0, left: 0, bottom: 0 }}
          barCategoryGap={geom.barCategoryGap}
          onMouseMove={(s) =>
            setFocus(typeof s?.activeTooltipIndex === "number" ? s.activeTooltipIndex : null)
          }
          onMouseLeave={() => setFocus(null)}
        >
          <BarCompareDefs id={id} activeColor={c[tone]} restColor={c.scale[1] ?? c.pale} />
          {!few && <CartesianGrid vertical={false} stroke={c.grid} strokeDasharray="3 5" />}
          <XAxis
            dataKey="label"
            tickLine={false}
            axisLine={false}
            tick={{ fill: c.faint, fontSize: 12 }}
            interval="preserveStartEnd"
            minTickGap={24}
            dy={8}
          />
          <Tooltip cursor={false} content={tooltipContent as never} />
          <Bar
            dataKey={current}
            radius={geom.radius}
            maxBarSize={geom.maxBarSize}
            background={{ fill: c.track, radius: geom.trackRadius }}
            animationDuration={700}
            animationEasing="ease-out"
          >
            {data.map((_, i) => (
              <Cell
                // Bars align 1:1 with Recharts data slots by index.
                // oxlint-disable-next-line react/no-array-index-key
                key={i}
                fill={i === active ? `url(#on-${id})` : `url(#off-${id})`}
                className="transition-colors duration-200"
              />
            ))}
            {few && (
              <LabelList
                dataKey={current}
                content={(p) => renderBarLabel(p, active, fmt, c.muted)}
              />
            )}
          </Bar>
          {prior && (
            <Line
              dataKey={prior}
              type="monotone"
              stroke={c.warm}
              strokeWidth={2}
              strokeDasharray="5 4"
              dot={false}
              activeDot={false}
              isAnimationActive={false}
            />
          )}
        </ComposedChart>
      </ResponsiveContainer>
    </ChartFrame>
  );
}
