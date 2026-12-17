import { formatCompact } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";

import { cn } from "../lib/utils";
import { ChartFrame } from "./chart-frame";
import { ChartTooltip } from "./chart-tooltip";
import { type ChartTone, TONE_BG, useChartColors } from "./use-chart-colors";

export type StackColumnsProps = {
  data: object[];
  series: { key: string; name: string; tone: ChartTone }[];
  height?: number;
  format: (v: number) => string;
  yFormat?: (v: number) => string;
  /** false when the card already names the parts (a chip legend with totals). */
  legend?: boolean;
};

/**
 * Stacked columns for a few periods split by a few parts (balance per institution per month). Parts are separated
 * by a card-coloured gap so they read without colour; only the top of each column is rounded. The legend sits above
 * the plot so the reader knows the parts before reading the bars, and the axis uses short Indonesian numbers.
 */
export function StackColumns({
  data,
  series,
  height = 260,
  format,
  yFormat = formatCompact,
  legend = true,
}: StackColumnsProps) {
  const c = useChartColors();
  const names = Object.fromEntries(series.map((s) => [s.key, s.name]));
  return (
    <div className="flex min-w-0 flex-1 flex-col">
      {legend && (
        <ul className="mb-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
          {series.map((s) => (
            <li key={s.key} className="flex items-center gap-1.5">
              <span className={cn("h-2.5 w-1 rounded-full", TONE_BG[s.tone])} />
              {s.name}
            </li>
          ))}
        </ul>
      )}
      <div className="sr-only">
        <table>
          <thead>
            <tr>
              <th scope="col">{m.chart_period()}</th>
              {series.map((s) => (
                <th key={s.key} scope="col">
                  {s.name}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {(data as Record<string, unknown>[]).map((row) => (
              <tr key={String(row.label)}>
                <th scope="row">{String(row.label)}</th>
                {series.map((s) => (
                  <td key={s.key}>{format(Number(row[s.key] ?? 0))}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <ChartFrame height={height}>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart
            data={data}
            margin={{ top: 4, right: 0, left: -8, bottom: 0 }}
            barCategoryGap="32%"
          >
            <CartesianGrid vertical={false} stroke={c.grid} strokeDasharray="3 5" />
            <XAxis
              dataKey="label"
              tickLine={false}
              axisLine={false}
              tick={{ fill: c.faint, fontSize: 12 }}
              dy={6}
            />
            <YAxis
              tickLine={false}
              axisLine={false}
              width={48}
              tick={{ fill: c.faint, fontSize: 12 }}
              tickFormatter={yFormat}
              tickCount={4}
            />
            <Tooltip
              cursor={{ fill: c.track, radius: 8 }}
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
            {series.map((s, i) => (
              <Bar
                key={s.key}
                dataKey={s.key}
                stackId="a"
                fill={c[s.tone]}
                stroke={c.card}
                strokeWidth={2}
                radius={i === series.length - 1 ? [8, 8, 2, 2] : 2}
                maxBarSize={48}
                animationDuration={600}
              />
            ))}
          </BarChart>
        </ResponsiveContainer>
      </ChartFrame>
    </div>
  );
}
