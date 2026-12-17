import { useId } from "react";
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  ReferenceDot,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import { cn } from "../lib/utils";
import { ChartFrame } from "./chart-frame";
import { niceScale } from "./nice-scale";
import { type ChartColors, type ChartTone, TONE_BG, useChartColors } from "./use-chart-colors";

const axis = (c: ChartColors) => ({
  tickLine: false,
  axisLine: false,
  tick: { fill: c.faint, fontSize: 12 },
});

const labelWidthOf = (labels: string[]) =>
  Math.min(176, Math.max(56, Math.ceil(Math.max(...labels.map((l) => l.length), 1) * 7.6) + 10));

function Tip({ title, rows }: { title: string; rows: { label: string; value: string }[] }) {
  return (
    <div className="rounded-md bg-popover px-3 py-2 text-sm shadow-pop ring-hairline">
      <div className="text-xs text-muted-foreground">{title}</div>
      {rows.map((r) => (
        <div key={r.label} className="flex justify-between gap-4 tabular">
          <span className="text-muted-foreground">{r.label}</span>
          <span className="font-semibold">{r.value}</span>
        </div>
      ))}
    </div>
  );
}

/** One measure over time as a soft area with the latest value marked, and an optional target line. */
export function TrendArea({
  points,
  format,
  target,
  facts,
  name = "Nilai",
  height = 220,
}: {
  points: { label: string; value: number }[];
  format: (v: number) => string;
  target?: { value: number; label: string };
  facts?: { label: string; value: string }[];
  name?: string;
  height?: number;
}) {
  const c = useChartColors();
  const id = useId().replace(/:/g, "");
  if (points.length === 0) return null;

  const values = points.map((p) => p.value).concat(target ? [target.value] : []);
  const lo = Math.min(...values);
  const hi = Math.max(...values);
  const y = niceScale([lo - (hi - lo) * 0.15, hi + (hi - lo) * 0.1], 4);
  const last = points[points.length - 1];

  return (
    <div className="flex flex-1 flex-col gap-3">
      {facts && (
        <dl className="flex flex-wrap gap-x-6 gap-y-1">
          {facts.map((f) => (
            <div key={f.label} className="flex items-baseline gap-2">
              <dt className="text-sm text-muted-foreground">{f.label}</dt>
              <dd className="text-sm font-semibold tabular">{f.value}</dd>
            </div>
          ))}
        </dl>
      )}
      <ChartFrame height={height}>
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={points} margin={{ top: 20, right: 56, left: 0, bottom: 0 }}>
            <defs>
              <linearGradient id={`a-${id}`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor={c.blue} stopOpacity={0.28} />
                <stop offset="100%" stopColor={c.blue} stopOpacity={0.02} />
              </linearGradient>
            </defs>
            <CartesianGrid vertical={false} stroke={c.grid} strokeDasharray="3 5" />
            <XAxis dataKey="label" {...axis(c)} interval="preserveStartEnd" minTickGap={24} />
            <YAxis
              {...axis(c)}
              domain={[y.min, y.max]}
              ticks={y.ticks.slice(1)}
              tickFormatter={(v: number) => format(v)}
              width={64}
            />
            <Tooltip
              cursor={{ stroke: c.grid }}
              content={({ active, payload }) => {
                const first = payload?.[0];
                if (!active || !first) return null;
                const payloadLabel = (first.payload as { label?: string } | undefined)?.label ?? "";
                return (
                  <Tip
                    title={payloadLabel}
                    rows={[{ label: name, value: format(Number(first.value)) }]}
                  />
                );
              }}
            />
            {target && (
              <ReferenceLine
                y={target.value}
                stroke={c.muted}
                strokeDasharray="4 4"
                label={{
                  value: target.label,
                  position: "insideTopLeft",
                  fill: c.muted,
                  fontSize: 12,
                }}
              />
            )}
            <Area
              dataKey="value"
              type="monotone"
              stroke={c.blue}
              strokeWidth={2}
              fill={`url(#a-${id})`}
              animationDuration={700}
              activeDot={{ r: 5, stroke: c.card, strokeWidth: 2 }}
            />
            {last && (
              <ReferenceDot
                x={last.label}
                y={last.value}
                r={5}
                fill={c.blue}
                stroke={c.card}
                strokeWidth={2}
                label={{
                  value: format(last.value),
                  position: "right",
                  fill: c.text,
                  fontSize: 12,
                  fontWeight: 600,
                }}
              />
            )}
          </AreaChart>
        </ResponsiveContainer>
      </ChartFrame>
    </div>
  );
}

type Row = { label: string; value: number };

type BarShapeProps = {
  y?: number;
  height?: number;
  index?: number;
  background?: { x?: number | null; width?: number | null };
};

function renderRankBar<T extends Row>(
  p: BarShapeProps,
  rows: T[],
  maxAxis: number,
  fillOf: (r: T) => string,
  format: (v: number) => string,
  c: ChartColors,
  notes: string[] | null,
  valueWidth: number,
  noteWidth: number,
) {
  const r = rows[p.index ?? 0];
  if (!r) return <g />;
  const bx = p.background?.x ?? 0;
  const bw = p.background?.width ?? 0;
  const y = p.y ?? 0;
  const h = p.height ?? 0;
  const w = Math.max((r.value / (maxAxis || 1)) * bw, 2);
  return (
    <g>
      <rect x={bx} y={y} width={w} height={h} rx={Math.min(4, h / 2)} fill={fillOf(r)} />
      <text
        x={bx + w + 8}
        y={y + h / 2}
        dominantBaseline="middle"
        fontSize={12}
        fontWeight={600}
        fill={c.text}
        className="tabular"
      >
        {format(r.value)}
      </text>
      {notes && (
        <text
          x={bx + bw + valueWidth + noteWidth}
          y={y + h / 2}
          textAnchor="end"
          dominantBaseline="middle"
          fontSize={12}
          fill={c.muted}
          className="tabular"
        >
          {notes[p.index ?? 0] ?? ""}
        </text>
      )}
    </g>
  );
}

function pickRankFill<T extends Row>(
  r: T,
  anyAccent: boolean,
  c: ChartColors,
  mark?: (r: T) => "warn" | "accent" | undefined,
): string {
  const m = mark?.(r);
  if (m === "warn") return c.warm;
  if (m === "accent") return c.blue;
  return anyAccent ? (c.scale[2] ?? c.pale) : c.blue;
}

/** Bars in order with the figure at the end of each. */
export function RankBars<T extends Row>({
  data,
  format = String,
  sort = false,
  max,
  target,
  note,
  noteLabel,
  mark,
}: {
  data: T[];
  format?: (v: number) => string;
  sort?: boolean;
  max?: number;
  target?: { value: number; label: string };
  note?: (r: T) => string | undefined;
  noteLabel?: string;
  mark?: (r: T) => "warn" | "accent" | undefined;
}) {
  const c = useChartColors();
  if (data.length === 0) return null;

  const rows = sort ? data.toSorted((a, b) => b.value - a.value) : data;
  const x = niceScale(
    [0, max ?? Math.max(...rows.map((r) => r.value), target?.value ?? 0, 1) * 1.08],
    4,
  );
  const anyAccent = rows.some((r) => mark?.(r) === "accent");
  const fillOf = (r: T) => pickRankFill(r, anyAccent, c, mark);
  const notes = note ? rows.map((r) => note(r) ?? "") : null;
  const noteWidth = notes
    ? Math.max(40, Math.max(...notes.map((n) => n.length), noteLabel?.length ?? 0) * 7 + 12)
    : 0;
  const valueWidth = Math.max(...rows.map((r) => format(r.value).length), 1) * 7.4 + 8;

  return (
    <div className="flex flex-1 flex-col">
      {noteLabel && (
        <div className="pr-1 text-right text-xs text-faint-foreground">{noteLabel}</div>
      )}
      <ChartFrame height={Math.max(140, rows.length * 32 + 40)}>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart
            data={rows}
            layout="vertical"
            margin={{
              top: target ? 20 : 4,
              right: noteWidth + valueWidth + 4,
              left: 0,
              bottom: 0,
            }}
            barCategoryGap="32%"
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
              width={labelWidthOf(rows.map((r) => r.label))}
            />
            <Tooltip
              cursor={{ fill: c.track, opacity: 0.4 }}
              content={({ active, payload }) => {
                const r = active ? (payload?.[0]?.payload as T | undefined) : undefined;
                if (!r) return null;
                const extraNote = note?.(r);
                return (
                  <Tip
                    title={r.label}
                    rows={[
                      { label: "Nilai", value: format(r.value) },
                      ...(extraNote ? [{ label: noteLabel ?? "", value: extraNote }] : []),
                    ]}
                  />
                );
              }}
            />
            {target && (
              <ReferenceLine
                x={target.value}
                stroke={c.text}
                strokeDasharray="4 3"
                label={{ value: target.label, position: "top", fill: c.text, fontSize: 12 }}
              />
            )}
            <Bar
              dataKey="value"
              background={{ fill: "transparent" }}
              shape={(p: unknown) =>
                renderRankBar(
                  p as BarShapeProps,
                  rows,
                  x.max,
                  fillOf,
                  format,
                  c,
                  notes,
                  valueWidth,
                  noteWidth,
                )
              }
              maxBarSize={16}
              animationDuration={700}
            />
          </BarChart>
        </ResponsiveContainer>
      </ChartFrame>
    </div>
  );
}

/** How much each row went up or down since last period, biggest rise first. */
export function ChangeBars({
  data,
  format = String,
  unit = "",
}: {
  data: { label: string; from: number; to: number }[];
  format?: (v: number) => string;
  unit?: string;
}) {
  const c = useChartColors();
  if (data.length === 0) return null;

  const rows = data
    .map((d) => ({ ...d, change: Math.round((d.to - d.from) * 10) / 10 }))
    .toSorted((a, b) => b.change - a.change);
  const m = Math.max(...rows.map((r) => Math.abs(r.change)), 1) * 1.35;
  const sign = (v: number) => (v > 0 ? `+${format(v)}` : v < 0 ? `−${format(-v)}` : format(0));

  const renderBar = (p: BarShapeProps) => {
    const r = rows[p.index ?? 0];
    if (!r) return <g />;
    const bx = p.background?.x ?? 0;
    const bw = p.background?.width ?? 0;
    const zero = bx + bw / 2;
    const w = Math.max((Math.abs(r.change) / m) * (bw / 2), 2);
    const y = p.y ?? 0;
    const h = p.height ?? 0;
    const up = r.change >= 0;
    return (
      <g>
        <rect
          x={up ? zero : zero - w}
          y={y}
          width={w}
          height={h}
          rx={Math.min(4, h / 2)}
          fill={up ? c.blue : c.warm}
        />
        <text
          x={up ? zero + w + 8 : zero - w - 8}
          y={y + h / 2}
          textAnchor={up ? "start" : "end"}
          dominantBaseline="middle"
          fontSize={12}
          fontWeight={600}
          fill={c.text}
          className="tabular"
        >
          {sign(r.change)}
          {unit}
        </text>
      </g>
    );
  };

  return (
    <div className="flex flex-1 flex-col gap-2">
      <ul className="flex gap-5 text-sm text-muted-foreground">
        <li className="flex items-center gap-2">
          <span className={cn("size-3 rounded-sm", TONE_BG.blue)} />
          Naik
        </li>
        <li className="flex items-center gap-2">
          <span className={cn("size-3 rounded-sm", TONE_BG.warm)} />
          Turun
        </li>
      </ul>
      <ChartFrame height={Math.max(140, rows.length * 30 + 16)}>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart
            data={rows}
            layout="vertical"
            margin={{ top: 0, right: 56, left: 0, bottom: 0 }}
            barCategoryGap="32%"
          >
            <XAxis type="number" domain={[-m, m]} hide />
            <YAxis
              type="category"
              dataKey="label"
              {...axis(c)}
              tick={{ fill: c.muted, fontSize: 12 }}
              width={labelWidthOf(rows.map((r) => r.label))}
            />
            <ReferenceLine x={0} stroke={c.grid} strokeWidth={2} />
            <Tooltip
              cursor={{ fill: c.track, opacity: 0.4 }}
              content={({ active, payload }) => {
                const r = active
                  ? (payload?.[0]?.payload as (typeof rows)[number] | undefined)
                  : undefined;
                return r ? (
                  <Tip
                    title={r.label}
                    rows={[
                      { label: "Sebelumnya", value: `${format(r.from)}${unit}` },
                      { label: "Sekarang", value: `${format(r.to)}${unit}` },
                    ]}
                  />
                ) : null;
              }}
            />
            <Bar
              dataKey="change"
              background={{ fill: "transparent" }}
              shape={renderBar}
              maxBarSize={16}
              animationDuration={700}
            />
          </BarChart>
        </ResponsiveContainer>
      </ChartFrame>
    </div>
  );
}

/** One whole split into parts: a single tall bar with each part's share printed where it fits, plus a breakdown list. */
export function SplitBar({
  parts,
  format,
}: {
  parts: { label: string; value: number; tone: ChartTone }[];
  format: (v: number) => string;
}) {
  const c = useChartColors();
  const total = parts.reduce((s, p) => s + p.value, 0) || 1;
  const row = Object.fromEntries(parts.map((p, i) => [`p${String(i)}`, p.value]));
  const share = (v: number) => `${String(Math.round((v / total) * 100))}%`;

  return (
    <div className="flex flex-1 flex-col gap-4">
      <div className="h-11">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart
            data={[row]}
            layout="vertical"
            margin={{ top: 0, right: 0, left: 0, bottom: 0 }}
            barCategoryGap={0}
          >
            <XAxis type="number" domain={[0, total]} hide />
            <YAxis type="category" hide />
            {parts.map((p, i) => (
              <Bar
                key={p.label}
                dataKey={`p${String(i)}`}
                stackId="s"
                fill={c[p.tone]}
                stroke={c.card}
                strokeWidth={2}
                isAnimationActive={false}
                radius={i === 0 ? [8, 0, 0, 8] : i === parts.length - 1 ? [0, 8, 8, 0] : 0}
                label={({
                  x,
                  y,
                  width,
                  height,
                }: {
                  x?: number | string;
                  y?: number | string;
                  width?: number | string;
                  height?: number | string;
                }) =>
                  Number(width) < 40 ? null : (
                    <text
                      x={Number(x) + Number(width) / 2}
                      y={Number(y) + Number(height) / 2}
                      textAnchor="middle"
                      dominantBaseline="middle"
                      fontSize={12}
                      fontWeight={600}
                      fill={p.tone === "pale" || p.tone === "amber" ? c.ink : c.card}
                      className="tabular"
                    >
                      {share(p.value)}
                    </text>
                  )
                }
              />
            ))}
          </BarChart>
        </ResponsiveContainer>
      </div>
      <ul className="flex flex-col gap-1 text-sm">
        {parts.map((p) => (
          <li
            key={p.label}
            className="flex min-h-8 items-center gap-3 border-b border-border/60 last:border-b-0"
          >
            <span className="flex flex-1 items-center gap-2">
              <span className={cn("size-3 shrink-0 rounded-sm", TONE_BG[p.tone])} />
              {p.label}
            </span>
            <span className="text-right font-semibold tabular">{format(p.value)}</span>
            <span className="w-12 text-right text-muted-foreground tabular">{share(p.value)}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
