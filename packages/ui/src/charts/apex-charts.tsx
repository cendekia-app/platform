import { cn } from "../lib/utils";
import { ApexChart } from "./apex-chart";
import { niceScale } from "./nice-scale";
import { type ChartTone, TONE_BG } from "./use-chart-colors";

const rowHeight = (n: number, per = 34) => Math.max(160, n * per + 40);

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

const isOther = (item: { label: string }) => item.label === "Lainnya";

function formatDayLabel(iso: string): string {
  return new Date(`${iso}T00:00:00Z`).toLocaleDateString("id-ID", {
    day: "numeric",
    month: "short",
    timeZone: "UTC",
  });
}

const DEFAULT_HEAT_SCALE: [string, string] = ["Rendah", "Tinggi"];

/** Box plots per row (min, quartiles, median, max) with an optional threshold line such as KKM. */
export function BoxPlot({
  data,
  threshold,
  thresholdLabel = "KKM",
  domain,
}: {
  data: { label: string; min: number; q1: number; median: number; q3: number; max: number }[];
  threshold?: number;
  thresholdLabel?: string;
  domain: [number, number];
}) {
  const x = niceScale(domain);
  return (
    <ApexChart
      type="boxPlot"
      height={rowHeight(data.length, 32)}
      series={[
        {
          name: "Nilai",
          data: data.map((d) => ({ x: d.label, y: [d.min, d.q1, d.median, d.q3, d.max] })),
        },
      ]}
      options={(c) => ({
        plotOptions: {
          bar: { horizontal: true, barHeight: "52%" },
          boxPlot: { colors: { upper: c.scale[2] ?? c.pale, lower: c.blue } },
        },
        stroke: { colors: [c.ink], width: 1.25 },
        xaxis: { min: x.min, max: x.max, tickAmount: x.intervals },
        grid: { xaxis: { lines: { show: true } }, yaxis: { lines: { show: false } } },
        annotations:
          threshold === undefined
            ? {}
            : {
                xaxis: [
                  {
                    x: threshold,
                    borderColor: c.warm,
                    strokeDashArray: 4,
                    label: {
                      text: `${thresholdLabel} ${String(threshold)}`,
                      orientation: "horizontal",
                      borderWidth: 0,
                      style: { background: c.warm, color: c.card, fontSize: "12px" },
                    },
                  },
                ],
              },
      })}
    />
  );
}

const TREEMAP_TONES = ["blue", "teal", "amber", "ink", "pale"] as const;

/**
 * Treemap of parts of a whole, one categorical tone per tile, every tile named with its value.
 * "Lainnya" stands for minor categories when two or more slices fall below `minShare`.
 */
export function TreemapChart({
  items,
  format,
  height = 260,
  minShare = 0.06,
}: {
  items: { label: string; value: number; tone?: ChartTone }[];
  format: (v: number) => string;
  height?: number;
  minShare?: number;
}) {
  const total = items.reduce((s, i) => s + i.value, 0) || 1;
  const minor = items.filter((i) => isOther(i) || i.value / total < minShare);
  const folded = minor.length >= 2 ? minor : items.filter(isOther);
  const kept = items.filter((i) => !folded.includes(i)).toSorted((x, y) => y.value - x.value);
  const otherValue = folded.reduce((s, i) => s + i.value, 0);
  const tiles: { label: string; value: number; tone: ChartTone }[] = [
    ...kept.map((i, n) => ({
      label: i.label,
      value: i.value,
      tone: i.tone ?? TREEMAP_TONES[n % 4] ?? "blue",
    })),
    ...(otherValue > 0 ? [{ label: "Lainnya", value: otherValue, tone: "pale" as ChartTone }] : []),
  ];

  return (
    <div className="flex flex-1 flex-col gap-2">
      <ApexChart
        type="treemap"
        height={height}
        series={[{ data: tiles.map((i) => ({ x: i.label, y: i.value })) }]}
        options={(c) => ({
          colors: tiles.map((i) => c[i.tone]),
          plotOptions: {
            treemap: {
              distributed: true,
              enableShades: false,
              borderRadius: 6,
              useFillColorAsStroke: false,
            },
          },
          stroke: { width: 3, colors: [c.card] },
          dataLabels: {
            enabled: true,
            style: {
              fontSize: "12px",
              fontWeight: 600,
              colors: [
                ({ dataPointIndex }: { dataPointIndex: number }) =>
                  tiles[dataPointIndex]?.tone === "pale" ? c.ink : c.card,
              ] as unknown as string[],
            },
            formatter: (text, o) => {
              const v = (o as { value?: number } | undefined)?.value ?? 0;
              return [String(text), `${format(v)} (${String(Math.round((v / total) * 100))}%)`];
            },
            offsetY: -2,
          },
          tooltip: { y: { formatter: (v: number) => format(v) } },
        })}
      />
    </div>
  );
}

/** School-day heatmap: weeks as columns, Monday to Saturday as rows; days under `alert` turn warm. */
export function CalendarHeat({
  days,
  domain,
  alert,
  unit = "%",
  scale = DEFAULT_HEAT_SCALE,
}: {
  days: { date: string; value: number | null }[];
  domain: [number, number];
  alert?: number;
  unit?: string;
  scale?: [string, string];
}) {
  const DOW = ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab"];
  const weeks: ({ date: string; value: number | null } | undefined)[][] = [];
  for (const d of days) {
    const at = new Date(`${d.date}T00:00:00Z`);
    const dow = (at.getUTCDay() + 6) % 7;
    if (dow === 6) continue;
    if (dow === 0 || weeks.length === 0) weeks.push([]);
    const curWeek = weeks[weeks.length - 1];
    if (curWeek) curWeek[dow] = d;
  }
  const series = DOW.map((name, r) => ({
    name,
    data: weeks.map((w) => {
      const first = w.find(Boolean);
      return { x: first ? formatDayLabel(first.date) : "", y: w[r]?.value ?? -1 };
    }),
  })).toReversed();
  const step = (domain[1] - domain[0]) / 4;

  return (
    <div className="flex flex-1 flex-col gap-2">
      <ApexChart
        type="heatmap"
        height={250}
        series={series}
        options={(c) => ({
          plotOptions: {
            heatmap: {
              radius: 5,
              enableShades: false,
              colorScale: {
                ranges: [
                  { from: -1, to: -0.5, color: c.track, name: "Libur" },
                  ...(alert === undefined
                    ? []
                    : [
                        {
                          from: 0,
                          to: alert - 0.001,
                          color: c.warm,
                          name: `Di bawah ${String(alert)}${unit}`,
                        },
                      ]),
                  ...[0, 1, 2, 3].map((i) => ({
                    from: Math.max(alert ?? -Infinity, domain[0] + i * step),
                    to: domain[0] + (i + 1) * step - 0.001,
                    color: c.scale[i + 1] ?? c.blue,
                    name: "",
                  })),
                  {
                    from: domain[1] - 0.001,
                    to: domain[1] + 1000,
                    color: c.scale[5] ?? c.ink,
                    name: "",
                  },
                ],
              },
            },
          },
          stroke: { width: 3, colors: [c.card] },
          xaxis: { labels: { rotate: 0, hideOverlappingLabels: true } },
          tooltip: { y: { formatter: (v: number) => (v < 0 ? "Libur" : `${String(v)}${unit}`) } },
        })}
      />
      <ul className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
        <li className="flex items-center gap-1.5">
          <span className="size-3 rounded-sm bg-chart-bar" />
          Libur
        </li>
        {alert !== undefined && (
          <li className="flex items-center gap-1.5">
            <span className="size-3 rounded-sm bg-accent-warm" />
            Di bawah {alert}
            {unit}
          </li>
        )}
        <li className="flex items-center gap-1.5">
          {scale[0]}
          <span className="flex gap-0.5">
            {["bg-scale-2", "bg-scale-3", "bg-scale-4", "bg-scale-5", "bg-scale-6"].map((b) => (
              <span key={b} className={cn("size-3 rounded-sm", b)} />
            ))}
          </span>
          {scale[1]}
        </li>
      </ul>
    </div>
  );
}

/** Dumbbells: where each row was and where it is now, the newer point solid. */
export function Dumbbells({
  data,
  labels,
  format = String,
  domain,
  height,
}: {
  data: { label: string; from: number; to: number }[];
  labels: [string, string];
  format?: (v: number) => string;
  domain: [number, number];
  height?: number;
}) {
  const x = niceScale(domain);
  return (
    <div className="flex flex-col gap-2">
      <ul className="flex flex-wrap gap-x-5 gap-y-1 text-sm text-muted-foreground">
        {labels.map((l, i) => (
          <li key={l} className="flex items-center gap-2">
            <span className={cn("size-3 rounded-full", i ? TONE_BG.blue : "bg-scale-3")} />
            {l}
          </li>
        ))}
      </ul>
      <ApexChart
        type="rangeBar"
        height={height ?? rowHeight(data.length, 30)}
        series={[
          {
            name: `${labels[0]} ke ${labels[1]}`,
            data: data.map((d) => ({ x: d.label, y: [d.from, d.to] })),
          },
        ]}
        options={(c) => ({
          plotOptions: {
            bar: {
              horizontal: true,
              isDumbbell: true,
              dumbbellColors: [[c.scale[2] ?? c.pale, c.blue]],
              barHeight: "28%",
            },
          },
          colors: [c.grid],
          xaxis: {
            min: x.min,
            max: x.max,
            tickAmount: x.intervals,
            labels: { formatter: (v: string) => format(Number(v)) },
          },
          grid: { xaxis: { lines: { show: true } }, yaxis: { lines: { show: false } } },
          tooltip: {
            custom: ({ dataPointIndex }: { dataPointIndex: number }) => {
              const d = data[dataPointIndex];
              if (!d) return "";
              return `<div class="px-3 py-2 text-xs"><b>${escapeHtml(d.label)}</b><br/>${escapeHtml(labels[0])}: ${escapeHtml(format(d.from))}<br/>${escapeHtml(labels[1])}: ${escapeHtml(format(d.to))}</div>`;
            },
          },
        })}
      />
    </div>
  );
}
