import { ArrowRightIcon } from "@heroicons/react/20/solid";
import { type CSSProperties, type ReactNode, useId } from "react";
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  LabelList,
  ReferenceArea,
  ReferenceLine,
  ResponsiveContainer,
  Sankey,
  Scatter,
  ScatterChart,
  Text,
  Tooltip,
  XAxis,
  YAxis,
  type SankeyLinkProps,
  type SankeyNodeProps,
} from "recharts";

import { cn } from "../lib/utils";
import { ChartFrame } from "./chart-frame";
import { ChartTooltip } from "./chart-tooltip";
import { niceScale } from "./nice-scale";
import { type ChartColors, type ChartTone, TONE_BG, useChartColors } from "./use-chart-colors";

const Wide = ({ children }: { children: ReactNode }) => (
  <div className="-mx-1 overflow-x-auto px-1">
    <div className="min-w-140">{children}</div>
  </div>
);

const axis = (c: ChartColors) => ({
  tickLine: false,
  axisLine: false,
  tick: { fill: c.faint, fontSize: 12 },
});

function buildWaterfallRows(steps: { label: string; value: number; kind?: "total" }[]) {
  const result: {
    label: string;
    base: number;
    bar: number;
    value: number;
    kind: "total" | "up" | "down";
  }[] = [];
  let run = 0;
  for (const s of steps) {
    if (s.kind === "total") {
      run = s.value;
      result.push({ label: s.label, base: 0, bar: s.value, value: s.value, kind: "total" });
    } else {
      const from = run;
      run += s.value;
      result.push({
        label: s.label,
        base: Math.min(from, run),
        bar: Math.abs(s.value),
        value: s.value,
        kind: s.value >= 0 ? "up" : "down",
      });
    }
  }
  return result;
}

/** Stepped funnel: each stage is a flat block that slopes into the next, stacked by series. */
export function FunnelArea({
  stages,
  series,
  height = 220,
}: {
  stages: { label: string; values: Record<string, number> }[];
  series: { key: string; name: string; tone: ChartTone }[];
  height?: number;
}) {
  const c = useChartColors();
  const id = useId().replace(/:/g, "");
  if (stages.length === 0) return null;

  const total = (i: number) => series.reduce((s, x) => s + (stages[i]?.values[x.key] ?? 0), 0);
  const first = total(0) || 1;
  const points = stages.flatMap((s, i) => {
    const next = stages[i + 1];
    const at = (v: Record<string, number>) =>
      Object.fromEntries(series.map((x) => [x.key, v[x.key] ?? 0]));
    const end = next ? at(next.values) : Object.fromEntries(series.map((x) => [x.key, 0]));
    return [
      { x: i, ...at(s.values) },
      { x: i + 0.55, ...at(s.values) },
      { x: i + 1, ...end },
    ];
  });

  return (
    <div className="flex flex-col gap-3">
      <ol
        className="grid grid-cols-(--cols) gap-2"
        style={{ "--cols": `repeat(${String(stages.length)}, minmax(0, 1fr))` } as CSSProperties}
      >
        {stages.map((s, i) => (
          <li key={s.label} className="flex min-w-0 items-start justify-between gap-1">
            <span className="min-w-0">
              <span className="line-clamp-2 text-sm text-muted-foreground">{s.label}</span>
              <span className="block truncate text-sm font-semibold tabular">
                {total(i).toLocaleString("id-ID")}{" "}
                <span className="hidden font-normal text-muted-foreground sm:inline">
                  ({Math.round((total(i) / first) * 100)}%)
                </span>
              </span>
            </span>
            {i < stages.length - 1 && (
              <ArrowRightIcon aria-hidden className="mt-3 size-4 shrink-0 text-faint-foreground" />
            )}
          </li>
        ))}
      </ol>
      <ChartFrame height={height}>
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={points} margin={{ top: 0, right: 0, left: 0, bottom: 0 }}>
            <defs>
              {series.map((x) => (
                <linearGradient key={x.key} id={`f-${id}-${x.key}`} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor={c[x.tone]} stopOpacity={1} />
                  <stop offset="100%" stopColor={c[x.tone]} stopOpacity={0.82} />
                </linearGradient>
              ))}
            </defs>
            <XAxis dataKey="x" type="number" domain={[0, stages.length]} hide />
            <YAxis hide domain={[0, "dataMax"]} />
            {series.map((x) => (
              <Area
                key={x.key}
                dataKey={x.key}
                name={x.name}
                stackId="f"
                type="linear"
                stroke="none"
                fill={`url(#f-${id}-${x.key})`}
                fillOpacity={1}
                isAnimationActive
                animationDuration={700}
              />
            ))}
            {stages.slice(1).map((s, i) => (
              <ReferenceLine key={s.label} x={i + 1} stroke={c.card} strokeWidth={4} />
            ))}
          </AreaChart>
        </ResponsiveContainer>
      </ChartFrame>
      {series.length > 1 && (
        <ul className="flex flex-wrap gap-x-5 gap-y-1 text-sm">
          {series.map((x) => (
            <li key={x.key} className="flex items-center gap-2">
              <span className={cn("size-3.5 rounded-sm", TONE_BG[x.tone])} />
              {x.name}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

/** Waterfall: opening total, movements, closing total. Increases blue, decreases hatched warm, totals ink. */
export function WaterfallChart({
  steps,
  format,
  height = 260,
}: {
  steps: { label: string; value: number; kind?: "total" }[];
  format: (v: number) => string;
  height?: number;
}) {
  const c = useChartColors();
  const id = useId().replace(/:/g, "");
  const data = buildWaterfallRows(steps);

  return (
    <Wide>
      <ChartFrame height={height}>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart
            data={data}
            margin={{ top: 24, right: 4, left: 4, bottom: 0 }}
            barCategoryGap="22%"
          >
            <defs>
              <pattern
                id={`h-${id}`}
                width="6"
                height="6"
                patternUnits="userSpaceOnUse"
                patternTransform="rotate(45)"
              >
                <rect width="6" height="6" fill={c.warm} fillOpacity={0.25} />
                <line x1="0" y1="0" x2="0" y2="6" stroke={c.warm} strokeWidth={3} />
              </pattern>
              <linearGradient id={`u-${id}`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor={c.blue} stopOpacity={0.8} />
                <stop offset="100%" stopColor={c.blue} />
              </linearGradient>
            </defs>
            <CartesianGrid vertical={false} stroke={c.grid} strokeDasharray="3 5" />
            <XAxis
              dataKey="label"
              {...axis(c)}
              interval={0}
              height={48}
              tick={({
                x,
                y,
                payload,
              }: {
                x?: number | string;
                y?: number | string;
                payload?: { value?: string | number };
              }) => (
                <Text
                  x={Number(x)}
                  y={Number(y) + 4}
                  width={64}
                  textAnchor="middle"
                  verticalAnchor="start"
                  fontSize={12}
                  fill={c.faint}
                  lineHeight={14}
                >
                  {String(payload?.value ?? "")}
                </Text>
              )}
            />
            <YAxis hide />
            <Tooltip
              cursor={{ fill: c.track, opacity: 0.5 }}
              content={({ active, payload }) => {
                const entry = payload?.[1];
                if (!active || !entry) return null;
                const row = entry.payload as (typeof data)[number] | undefined;
                if (!row) return null;
                return (
                  <div className="rounded-md bg-popover px-3 py-2 text-sm shadow-pop ring-hairline">
                    <div className="text-xs text-muted-foreground">{row.label}</div>
                    <div className="font-semibold tabular">{format(row.value)}</div>
                  </div>
                );
              }}
            />
            <Bar dataKey="base" stackId="w" fill="transparent" isAnimationActive={false} />
            <Bar dataKey="bar" stackId="w" radius={6} animationDuration={700}>
              {data.map((d) => {
                let fill = `url(#h-${id})`;
                if (d.kind === "total") fill = c.ink;
                else if (d.kind === "up") fill = `url(#u-${id})`;
                return <Cell key={d.label} fill={fill} />;
              })}
              <LabelList
                dataKey="value"
                content={({ x, y, width, index }) => {
                  const d = data[Number(index)];
                  if (!d) return null;
                  return (
                    <text
                      x={Number(x) + Number(width) / 2}
                      y={Number(y) - 8}
                      textAnchor="middle"
                      fontSize={12}
                      fill={c.muted}
                      className="tabular"
                    >
                      {(d.kind === "up" ? "+" : "") + format(d.value)}
                    </text>
                  );
                }}
              />
            </Bar>
          </BarChart>
        </ResponsiveContainer>
      </ChartFrame>
    </Wide>
  );
}

/** Histogram of scores with a threshold: bins under it are hatched warm, the rest a blue gradient. */
export function HistogramChart({
  bins,
  threshold,
  thresholdLabel = "KKM",
  unit,
  height = 240,
}: {
  bins: { from: number; to: number; count: number }[];
  threshold?: number;
  thresholdLabel?: string;
  unit: string;
  height?: number;
}) {
  const c = useChartColors();
  const id = useId().replace(/:/g, "");
  const data = bins.map((b) => ({
    label: String(Math.round(b.from)),
    mid: (b.from + b.to) / 2,
    count: b.count,
    low: threshold !== undefined && b.to <= threshold,
  }));
  const at = threshold === undefined ? -1 : data.findIndex((d) => d.mid > threshold);
  const thresholdRow = at > 0 ? data[at] : undefined;

  return (
    <ChartFrame height={height}>
      <ResponsiveContainer width="100%" height="100%">
        <BarChart
          data={data}
          margin={{ top: 20, right: 0, left: 0, bottom: 0 }}
          barCategoryGap="8%"
        >
          <defs>
            <pattern
              id={`h-${id}`}
              width="6"
              height="6"
              patternUnits="userSpaceOnUse"
              patternTransform="rotate(45)"
            >
              <rect width="6" height="6" fill={c.warm} fillOpacity={0.2} />
              <line x1="0" y1="0" x2="0" y2="6" stroke={c.warm} strokeWidth={3} />
            </pattern>
            <linearGradient id={`b-${id}`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={c.blue} stopOpacity={0.75} />
              <stop offset="100%" stopColor={c.blue} />
            </linearGradient>
          </defs>
          <CartesianGrid vertical={false} stroke={c.grid} strokeDasharray="3 5" />
          <XAxis dataKey="label" {...axis(c)} interval={1} />
          <YAxis hide />
          <Tooltip
            cursor={{ fill: c.track, opacity: 0.5 }}
            content={(p) => (
              <ChartTooltip
                active={p.active}
                payload={p.payload}
                label={p.label !== undefined ? `Nilai ${String(p.label)}` : undefined}
                format={(v) => `${String(v)} ${unit}`}
              />
            )}
          />
          <Bar dataKey="count" name={unit} radius={[6, 6, 2, 2]} animationDuration={700}>
            {data.map((d) => (
              <Cell key={d.label} fill={d.low ? `url(#h-${id})` : `url(#b-${id})`} />
            ))}
          </Bar>
          {thresholdRow && (
            <ReferenceLine
              x={thresholdRow.label}
              stroke={c.ink}
              strokeDasharray="4 4"
              label={{
                value: `${thresholdLabel} ${String(threshold)}`,
                position: "top",
                fill: c.text,
                fontSize: 12,
              }}
            />
          )}
        </BarChart>
      </ResponsiveContainer>
    </ChartFrame>
  );
}

/** Two measures per person split by a threshold on each: the low-low corner is tinted and its points warm. */
export function QuadrantChart({
  points,
  xDomain,
  yDomain,
  xSplit,
  ySplit,
  xLabel,
  yLabel,
  height = 300,
}: {
  points: { id: string; label: string; x: number; y: number }[];
  xDomain: [number, number];
  yDomain: [number, number];
  xSplit: number;
  ySplit: number;
  xLabel: string;
  yLabel: string;
  height?: number;
}) {
  const c = useChartColors();
  const risk = points.filter((p) => p.x < xSplit && p.y < ySplit);
  const rest = points.filter((p) => !(p.x < xSplit && p.y < ySplit));
  const sx = niceScale(xDomain, 6);
  const sy = niceScale(yDomain, 6);

  return (
    <ChartFrame height={height}>
      <ResponsiveContainer width="100%" height="100%">
        <ScatterChart margin={{ top: 8, right: 8, left: -12, bottom: 8 }}>
          <CartesianGrid stroke={c.grid} strokeDasharray="3 5" />
          <ReferenceArea
            x1={sx.min}
            x2={xSplit}
            y1={sy.min}
            y2={ySplit}
            fill={c.warm}
            fillOpacity={0.08}
            stroke="none"
          />
          <XAxis
            type="number"
            dataKey="x"
            name={xLabel}
            domain={[sx.min, sx.max]}
            ticks={sx.ticks}
            {...axis(c)}
            unit="%"
          />
          <YAxis
            type="number"
            dataKey="y"
            name={yLabel}
            domain={[sy.min, sy.max]}
            ticks={sy.ticks}
            {...axis(c)}
          />
          <ReferenceLine x={xSplit} stroke={c.muted} strokeDasharray="4 4" />
          <ReferenceLine y={ySplit} stroke={c.muted} strokeDasharray="4 4" />
          <Tooltip
            cursor={{ strokeDasharray: "3 3" }}
            content={({ active, payload }) => {
              const pt = payload?.[0]?.payload as { x?: number; y?: number } | undefined;
              if (!active || !pt) return null;
              return (
                <div className="rounded-md bg-popover px-3 py-2 text-sm tabular shadow-pop ring-hairline">
                  {xLabel} {String(pt.x ?? 0)}% · {yLabel} {String(pt.y ?? 0)}
                </div>
              );
            }}
          />
          <Scatter data={rest} fill={c.blue} fillOpacity={0.75} />
          <Scatter data={risk} fill={c.card} stroke={c.warm} strokeWidth={2} />
        </ScatterChart>
      </ResponsiveContainer>
    </ChartFrame>
  );
}

/**
 * Sankey of money or people moving between stages: rounded nodes in categorical tones, links fading from source to
 * target, label and value beside each node.
 */
export function SankeyFlow({
  nodes,
  links,
  format,
  height = 300,
}: {
  nodes: { name: string; tone: ChartTone }[];
  links: { source: number; target: number; value: number }[];
  format: (v: number) => string;
  height?: number;
}) {
  const c = useChartColors();
  const id = useId().replace(/:/g, "");
  if (nodes.length === 0) return null;

  const totals = nodes.map((_, i) =>
    Math.max(
      links.filter((l) => l.target === i).reduce((s, l) => s + l.value, 0),
      links.filter((l) => l.source === i).reduce((s, l) => s + l.value, 0),
    ),
  );
  const isSource = (i: number) => !links.some((l) => l.target === i);
  const isSink = (i: number) => !links.some((l) => l.source === i);
  const labelWidth = (i: number) =>
    ((nodes[i]?.name.length ?? 0) + format(totals[i] ?? 0).length) * 7 + 20;
  const left = Math.max(0, ...nodes.map((_, i) => (isSource(i) ? labelWidth(i) : 0)));
  const right = Math.max(0, ...nodes.map((_, i) => (isSink(i) ? labelWidth(i) : 0)));

  const renderNode = (p: SankeyNodeProps) => {
    const n = nodes[p.index];
    if (!n) return <g />;
    const before = isSource(p.index);
    return (
      <g>
        <rect x={p.x} y={p.y} width={p.width} height={p.height} rx={4} fill={c[n.tone]} />
        <text
          x={before ? p.x - 8 : p.x + p.width + 8}
          y={p.y + p.height / 2}
          textAnchor={before ? "end" : "start"}
          dominantBaseline="middle"
          fontSize={12}
          fill={c.text}
        >
          <tspan fontWeight={600}>{n.name}</tspan>
          <tspan dx={6} fill={c.muted} className="tabular">
            {format(totals[p.index] ?? 0)}
          </tspan>
        </text>
      </g>
    );
  };

  const renderLink = (p: SankeyLinkProps) => {
    const s = p.payload.source as unknown as { index?: number };
    const t = p.payload.target as unknown as { index?: number };
    const srcTone = nodes[s.index ?? 0]?.tone ?? "blue";
    const tgtTone = nodes[t.index ?? 0]?.tone ?? "teal";
    const g = `l-${id}-${String(p.index)}`;
    return (
      <g>
        <defs>
          <linearGradient id={g} x1="0" x2="1" y1="0" y2="0">
            <stop offset="0%" stopColor={c[srcTone]} stopOpacity={0.45} />
            <stop offset="100%" stopColor={c[tgtTone]} stopOpacity={0.25} />
          </linearGradient>
        </defs>
        <path
          d={`M${String(p.sourceX)},${String(p.sourceY)} C${String(p.sourceControlX)},${String(p.sourceY)} ${String(p.targetControlX)},${String(p.targetY)} ${String(p.targetX)},${String(p.targetY)}`}
          fill="none"
          stroke={`url(#${g})`}
          strokeWidth={Math.max(1, p.linkWidth)}
        />
      </g>
    );
  };

  return (
    <Wide>
      <ChartFrame height={height}>
        <ResponsiveContainer width="100%" height="100%">
          <Sankey
            data={{ nodes: nodes.map((n) => ({ name: n.name })), links }}
            node={renderNode}
            link={renderLink}
            nodeWidth={12}
            nodePadding={24}
            sort={false}
            margin={{ top: 8, right, bottom: 8, left }}
            iterations={64}
          >
            <Tooltip
              content={({ active, payload }) => {
                const item = payload?.[0];
                if (!active || !item) return null;
                const p = item.payload as {
                  payload?: {
                    source?: { name: string };
                    target?: { name: string };
                    value?: number;
                    name?: string;
                  };
                };
                const v = p.payload;
                return (
                  <div className="rounded-md bg-popover px-3 py-2 text-sm shadow-pop ring-hairline">
                    {v?.source ? `${v.source.name} → ${v.target?.name ?? ""}` : v?.name}
                    <div className="font-semibold tabular">
                      {format(Number(v?.value ?? item.value))}
                    </div>
                  </div>
                );
              }}
            />
          </Sankey>
        </ResponsiveContainer>
      </ChartFrame>
    </Wide>
  );
}

type GoalRow = { label: string; value: number; goal?: number };
type GoalShape = {
  y?: number;
  height?: number;
  index?: number;
  background?: { x?: number | null; width?: number | null };
};

function isGoalMissed(row: GoalRow, goodWhenHigh: boolean): boolean {
  if (row.goal === undefined) return false;
  return goodWhenHigh ? row.value < row.goal : row.value > row.goal;
}

function renderGoalBar(
  p: GoalShape,
  rows: GoalRow[],
  maxAxis: number,
  goodWhenHigh: boolean,
  c: ChartColors,
  format: (v: number) => string,
) {
  const r = rows[p.index ?? 0];
  if (!r) return <g />;
  const bx = p.background?.x ?? 0;
  const unit = (p.background?.width ?? 0) / (maxAxis || 1);
  const y = p.y ?? 0;
  const h = p.height ?? 0;
  const end = bx + r.value * unit;
  const gx = r.goal === undefined ? undefined : bx + r.goal * unit;
  const labelAt = Math.max(end, gx ?? 0) + 8;
  return (
    <g>
      <rect
        x={bx}
        y={y}
        width={Math.max(r.value * unit, 0)}
        height={h}
        rx={Math.min(6, h / 2)}
        fill={isGoalMissed(r, goodWhenHigh) ? c.warm : c.blue}
      />
      {gx !== undefined && (
        <rect x={gx - 1.5} y={y - 3} width={3} height={h + 6} rx={1.5} fill={c.text} />
      )}
      <text
        x={labelAt}
        y={y + h / 2}
        dominantBaseline="middle"
        fontSize={12}
        fontWeight={600}
        fill={c.text}
        className="tabular"
      >
        {format(r.value)}
      </text>
    </g>
  );
}

/** Horizontal bars with a goal marker: target or last period on a soft track. */
export function GoalBars({
  data,
  format = String,
  goodWhenHigh = true,
  max,
  sort = false,
  goalName = "Target",
  valueName = "Nilai",
}: {
  data: GoalRow[];
  format?: (v: number) => string;
  goodWhenHigh?: boolean;
  max?: number;
  sort?: boolean;
  goalName?: string;
  valueName?: string;
}) {
  const c = useChartColors();
  if (data.length === 0) return null;

  const rows = sort ? data.toSorted((a, b) => b.value - a.value) : data;
  const x = niceScale(
    [0, max ?? Math.max(...rows.flatMap((r) => [r.value, r.goal ?? 0]), 1) * 1.12],
    4,
  );
  const labelWidth = Math.min(
    176,
    Math.max(56, Math.ceil(Math.max(...rows.map((r) => r.label.length), 1) * 7.6) + 10),
  );

  return (
    <ChartFrame height={Math.max(160, rows.length * 34 + 32)}>
      <ResponsiveContainer width="100%" height="100%">
        <BarChart
          data={rows}
          layout="vertical"
          margin={{ top: 0, right: 8, left: 0, bottom: 0 }}
          barCategoryGap="30%"
        >
          <CartesianGrid horizontal={false} stroke={c.grid} strokeDasharray="3 5" />
          <XAxis
            type="number"
            domain={[0, x.max]}
            ticks={x.ticks}
            {...axis(c)}
            tickFormatter={(v: number) => format(v)}
          />
          <YAxis
            type="category"
            dataKey="label"
            {...axis(c)}
            tick={{ fill: c.muted, fontSize: 12 }}
            width={labelWidth}
          />
          <Tooltip
            cursor={{ fill: c.track, opacity: 0.4 }}
            content={({ active, payload }) => {
              const r = active ? (payload?.[0]?.payload as GoalRow | undefined) : undefined;
              return r ? (
                <div className="rounded-md bg-popover px-3 py-2 text-sm shadow-pop ring-hairline">
                  <div className="text-xs text-muted-foreground">{r.label}</div>
                  <div className="tabular">
                    <span className="font-semibold">{format(r.value)}</span>{" "}
                    {valueName.toLowerCase()}
                  </div>
                  {r.goal !== undefined && (
                    <div className="text-muted-foreground tabular">
                      {goalName} {format(r.goal)}
                    </div>
                  )}
                </div>
              ) : null;
            }}
          />
          <Bar
            dataKey="value"
            name={valueName}
            background={{ fill: c.track, radius: 6 }}
            shape={(p: unknown) =>
              renderGoalBar(p as GoalShape, rows, x.max, goodWhenHigh, c, format)
            }
            animationDuration={700}
          />
        </BarChart>
      </ResponsiveContainer>
    </ChartFrame>
  );
}
