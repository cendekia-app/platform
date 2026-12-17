import { ChevronRightIcon } from "@heroicons/react/20/solid";
import type { CSSProperties, ReactNode } from "react";

import { cn } from "../lib/utils";
import { Sparkline } from "./sparkline";
import { type ChartTone, TONE_BG } from "./use-chart-colors";

/** The one number a card leads with: large proportional figure, plain context sentence, optional trend. */
export function HeroFigure({
  value,
  unit,
  context,
  spark,
  className,
}: {
  value: ReactNode;
  unit?: ReactNode;
  context?: ReactNode;
  spark?: number[];
  className?: string;
}) {
  return (
    <div className={cn("flex flex-col gap-2", className)}>
      <p className="flex items-baseline gap-2">
        <span className="text-5xl font-semibold tracking-display">{value}</span>
        {unit && <span className="text-base text-muted-foreground">{unit}</span>}
      </p>
      {context && <p className="max-w-prose text-sm text-muted-foreground">{context}</p>}
      {spark && <Sparkline values={spark} fluid height={56} className="mt-2 text-primary" />}
    </div>
  );
}

export type MeterRow = {
  label: string;
  value: number;
  max: number;
  target?: number;
  note?: ReactNode;
  warn?: boolean;
};

/**
 * Meter list: one ratio per named row against its own whole or limit. Bars share a left edge; the target is a
 * tick on the track; a row that misses turns warm.
 */
export function MeterList({
  rows,
  format,
  noteLabel,
}: {
  rows: MeterRow[];
  format: (v: number) => string;
  noteLabel?: string;
}) {
  return (
    <div className="flex flex-1 flex-col gap-1">
      {noteLabel && <p className="self-end text-xs text-faint-foreground">{noteLabel}</p>}
      <ul className="flex flex-col gap-3">
        {rows.map((r) => {
          const safeMax = r.max > 0 ? r.max : 1;
          const pct = Math.max(0, Math.min(100, (r.value / safeMax) * 100));
          const targetPct =
            r.target === undefined
              ? undefined
              : Math.max(0, Math.min(100, (r.target / safeMax) * 100));
          return (
            <li key={r.label} className="flex flex-col gap-1.5 text-sm">
              <span className="flex items-baseline gap-3">
                <span className="min-w-0 flex-1 truncate text-muted-foreground">{r.label}</span>
                <span className="font-semibold tabular">{format(r.value)}</span>
                {r.note !== undefined && (
                  <span className="w-14 text-right text-xs text-muted-foreground tabular">
                    {r.note}
                  </span>
                )}
              </span>
              <span className="relative h-2 rounded-full bg-chart-bar">
                <span
                  className={cn(
                    "absolute inset-y-0 left-0 w-(--pct) rounded-full",
                    r.warn ? "bg-accent-warm" : "bg-primary",
                  )}
                  style={{ "--pct": `${String(pct)}%` } as CSSProperties}
                />
                {targetPct !== undefined && (
                  <span
                    className="absolute -inset-y-1 left-(--at) w-0.5 -translate-x-1/2 rounded-full bg-foreground"
                    style={{ "--at": `${String(targetPct)}%` } as CSSProperties}
                  />
                )}
              </span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

/**
 * Ranked table: rank, name, inline bar on one shared scale, figure, and change since last period.
 */
export function RankTable({
  rows,
  format,
  goodWhenHigh = true,
  previousLabel = "vs periode lalu",
  limit,
}: {
  rows: { label: string; value: number; previous?: number; hint?: string }[];
  format: (v: number) => string;
  goodWhenHigh?: boolean;
  previousLabel?: string;
  limit?: number;
}) {
  const sorted = rows.toSorted((a, b) => b.value - a.value).slice(0, limit);
  const max = Math.max(...sorted.map((r) => r.value), 1);

  return (
    <table className="w-full flex-1 text-sm">
      <thead>
        <tr className="text-xs text-faint-foreground">
          <th className="w-8 pb-2 text-left font-normal">#</th>
          <th className="pb-2 text-left font-normal">Nama</th>
          <th className="hidden w-2/5 pb-2 font-normal @lg:table-cell">
            <span className="sr-only">Proporsi</span>
          </th>
          <th className="pb-2 text-right font-normal">Jumlah</th>
          <th className="w-20 pb-2 text-right font-normal">{previousLabel}</th>
        </tr>
      </thead>
      <tbody>
        {sorted.map((r, i) => {
          const diff = r.previous === undefined ? null : r.value - r.previous;
          const good = diff === null || diff === 0 ? null : diff > 0 === goodWhenHigh;
          const diffClass =
            good === null ? "text-muted-foreground" : good ? "text-success" : "text-accent-warm";
          let diffLabel = "";
          if (diff !== null) {
            diffLabel = diff === 0 ? "0" : `${diff > 0 ? "+" : "−"}${format(Math.abs(diff))}`;
          }
          return (
            <tr key={r.label} className="border-t border-border">
              <td className="py-2 text-faint-foreground tabular">{i + 1}</td>
              <td className="py-2">
                {r.label}
                {r.hint && <span className="ml-2 text-xs text-muted-foreground">{r.hint}</span>}
              </td>
              <td className="hidden py-2 pr-4 @lg:table-cell">
                <span className="sr-only">{format(r.value)}</span>
                <span aria-hidden className="block h-1.5 rounded-full bg-chart-bar">
                  <span
                    className="block h-full w-(--pct) rounded-full bg-primary"
                    style={{ "--pct": `${String((r.value / max) * 100)}%` } as CSSProperties}
                  />
                </span>
              </td>
              <td className="py-2 text-right font-semibold tabular">{format(r.value)}</td>
              <td className={cn("py-2 text-right text-xs tabular", diffClass)}>{diffLabel}</td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}

/**
 * 100% stacked rows: several wholes split the same way, compared on one axis.
 */
export function StackRows({
  rows,
  series,
}: {
  rows: { label: string; parts: number[] }[];
  series: { name: string; tone: ChartTone }[];
}) {
  return (
    <div className="flex flex-1 flex-col gap-3">
      <ul className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
        {series.map((s) => (
          <li key={s.name} className="flex items-center gap-1.5">
            <span className={cn("size-3 rounded-sm", TONE_BG[s.tone])} />
            {s.name}
          </li>
        ))}
      </ul>
      <ul className="flex flex-col gap-2">
        {rows.map((r) => {
          const total = r.parts.reduce((a, b) => a + b, 0) || 1;
          return (
            <li key={r.label} className="grid grid-cols-4 items-center gap-3 text-sm">
              <span className="truncate text-muted-foreground">{r.label}</span>
              <span className="col-span-3 flex h-6 gap-0.5 overflow-hidden rounded-md">
                {r.parts.map((p, i) => {
                  const s = series[i];
                  if (!s || p <= 0) return null;
                  const share = (p / total) * 100;
                  const dark = s.tone !== "pale" && s.tone !== "amber";
                  return (
                    <span
                      key={s.name}
                      title={`${s.name}: ${String(p)}`}
                      className={cn(
                        "flex w-(--pct) items-center justify-center text-xs font-semibold tabular",
                        TONE_BG[s.tone],
                        dark ? "text-primary-foreground" : "text-foreground",
                      )}
                      style={{ "--pct": `${String(share)}%` } as CSSProperties}
                    >
                      {share >= 12 ? `${String(Math.round(share))}%` : ""}
                    </span>
                  );
                })}
              </span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

/**
 * Stage strip: where work sits right now, one block per step of a process, the step needing attention in warm.
 */
export function StageStrip({
  stages,
  format = String,
}: {
  stages: { label: string; value: number; hint?: string; warn?: boolean }[];
  format?: (v: number) => string;
}) {
  return (
    <ol className="flex flex-1 flex-col gap-2 @2xl:flex-row @2xl:items-stretch">
      {stages.map((s, i) => (
        <li key={s.label} className="flex flex-1 items-center gap-2">
          <div
            className={cn(
              "flex flex-1 items-center justify-between gap-3 self-stretch rounded-xl px-4 py-3 @2xl:flex-col @2xl:items-start @2xl:p-4",
              s.warn ? "bg-warning-soft" : "bg-muted",
            )}
          >
            <span className="flex flex-col gap-0.5">
              <span className="text-sm text-muted-foreground">{s.label}</span>
              {s.hint && <span className="text-xs text-muted-foreground">{s.hint}</span>}
            </span>
            <span
              className={cn(
                "text-2xl font-semibold tracking-display tabular @2xl:text-3xl",
                s.warn && "text-accent-warm",
              )}
            >
              {format(s.value)}
            </span>
          </div>
          {i < stages.length - 1 && (
            <ChevronRightIcon
              aria-hidden
              className="hidden size-4 shrink-0 text-faint-foreground @2xl:block"
            />
          )}
        </li>
      ))}
    </ol>
  );
}

/** Numbered top list for names too long for a bar label (book titles, merchants). */
export function TopList({
  items,
  format,
}: {
  items: { label: string; value: number; sub?: string }[];
  format: (v: number) => string;
}) {
  const max = Math.max(...items.map((i) => i.value), 1);
  return (
    <ol className="flex flex-col gap-2">
      {items.map((it, i) => (
        <li key={it.label} className="flex items-center gap-3 text-sm">
          <span
            className={cn(
              "grid size-7 shrink-0 place-items-center rounded-full text-xs font-semibold tabular",
              i === 0 ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground",
            )}
          >
            {i + 1}
          </span>
          <span className="flex min-w-0 flex-1 flex-col gap-1">
            <span className="truncate">
              {it.label}
              {it.sub && <span className="ml-2 text-xs text-muted-foreground">{it.sub}</span>}
            </span>
            <span className="block h-1 rounded-full bg-chart-bar">
              <span
                className="block h-full w-(--pct) rounded-full bg-primary/60"
                style={{ "--pct": `${String((it.value / max) * 100)}%` } as CSSProperties}
              />
            </span>
          </span>
          <span className="font-semibold tabular">{format(it.value)}</span>
        </li>
      ))}
    </ol>
  );
}

/**
 * Small multiples: one tile per item with its figure and trend line, all on the same layout.
 */
export function SparkTiles({
  items,
  format,
}: {
  items: { label: string; value: number; series: number[]; warn?: boolean }[];
  format: (v: number) => string;
}) {
  return (
    <ul className="grid flex-1 grid-cols-2 gap-2 @xl:grid-cols-4">
      {items.map((it) => (
        <li key={it.label} className="flex flex-col justify-between gap-2 rounded-xl bg-muted p-3">
          <span className="truncate text-xs text-muted-foreground">{it.label}</span>
          <span
            className={cn(
              "text-xl font-semibold tracking-tight tabular",
              it.warn && "text-accent-warm",
            )}
          >
            {format(it.value)}
          </span>
          <Sparkline
            values={it.series}
            fluid
            height={28}
            className={it.warn ? "text-accent-warm" : "text-primary"}
          />
        </li>
      ))}
    </ul>
  );
}

/** 2×2 crosstab: two yes/no questions, the count in each cell, the cell needing attention in warm. */
export function CrossTab({
  rows,
  cols,
  cells,
  warn,
}: {
  rows: [string, string];
  cols: [string, string];
  cells: [[number, number], [number, number]];
  warn: [number, number];
}) {
  return (
    <div className="grid flex-1 grid-cols-5 grid-rows-5 gap-2 text-sm">
      <span />
      {cols.map((c) => (
        <span key={c} className="col-span-2 self-end text-center text-xs text-muted-foreground">
          {c}
        </span>
      ))}
      {rows.map((r, i) => (
        <div key={r} className="contents">
          <span className="row-span-2 self-center text-xs text-muted-foreground">{r}</span>
          {(cells[i] ?? []).map((v, j) => {
            const hot = warn[0] === i && warn[1] === j;
            return (
              <span
                key={cols[j] ?? String(j)}
                className={cn(
                  "col-span-2 row-span-2 flex flex-col items-center justify-center rounded-xl",
                  hot ? "bg-warning-soft text-accent-warm" : "bg-muted",
                )}
              >
                <span className="text-3xl font-semibold tracking-display tabular">{v}</span>
                <span className="text-xs text-muted-foreground">murid</span>
              </span>
            );
          })}
        </div>
      ))}
    </div>
  );
}
