import type { CSSProperties } from "react";
import { Cell, Pie, PieChart, ResponsiveContainer, Tooltip } from "recharts";

import { ChartTooltip } from "./chart-tooltip";
import { type ChartTone, useChartColors } from "./use-chart-colors";

export type Slice = { name: string; value: number; tone: ChartTone };

export type SegmentRingProps = {
  data: Slice[];
  /** The total in the ring's hole: a quiet label over the figure. */
  center?: { label: string; value: string };
  height?: number;
  format: (v: number) => string;
};

/**
 * Segmented ring: a closed ring (the slices always add up to 100%) split by hairlines in the card colour, the total
 * in the middle. No angular gaps, so it never reads as a missing share (Fariz, 8 Dec 2026).
 */
export function SegmentRing({ data, center, height = 220, format }: SegmentRingProps) {
  const c = useChartColors();
  return (
    <div className="flex flex-1 flex-col justify-center">
      <div className="relative h-(--h)" style={{ "--h": `${height}px` } as CSSProperties}>
        <ResponsiveContainer width="100%" height="100%">
          <PieChart>
            <Tooltip
              content={(p) => (
                <ChartTooltip
                  active={p.active}
                  payload={p.payload}
                  label={p.label}
                  format={format}
                />
              )}
            />
            <Pie
              data={data}
              dataKey="value"
              nameKey="name"
              innerRadius="80%"
              outerRadius="94%"
              paddingAngle={0}
              cornerRadius={2}
              stroke={c.card}
              strokeWidth={2}
              startAngle={90}
              endAngle={-270}
              animationDuration={600}
            >
              {data.map((d) => (
                <Cell key={d.name} fill={c[d.tone]} />
              ))}
            </Pie>
          </PieChart>
        </ResponsiveContainer>
        {center && (
          <div className="pointer-events-none absolute inset-0 grid place-items-center text-center">
            <div>
              <div className="text-sm text-muted-foreground">{center.label}</div>
              <div className="mt-0.5 text-2xl font-semibold tracking-tight tabular">
                {center.value}
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
