import { type CSSProperties, useState } from "react";

import { cn } from "../lib/utils";

export type FunnelStage = { label: string; value: number };

const defaultFormat = (v: number) => v.toLocaleString("id-ID");

function buildFunnelPath(stages: FunnelStage[], first: number, i: number): string {
  const cur = stages[i];
  if (!cur) return "";
  const next = stages[i + 1] ?? cur;
  const half = (v: number) => 7 + (v / first) * 43;
  const a = half(cur.value);
  const b = half(next.value);
  const x0 = i * 100;
  const xm = x0 + 46;
  const x1 = x0 + 100;
  const xc = (xm + x1) / 2;
  return `M${String(x0)} ${String(50 - a)}L${String(xm)} ${String(50 - a)}C${String(xc)} ${String(50 - a)} ${String(xc)} ${String(50 - b)} ${String(x1)} ${String(50 - b)}L${String(x1)} ${String(50 + b)}C${String(xc)} ${String(50 + b)} ${String(xc)} ${String(50 + a)} ${String(xm)} ${String(50 + a)}L${String(x0)} ${String(50 + a)}Z`;
}

/**
 * Funnel as one centred shape: each stage is a flat band that eases into the next with an S-curve,
 * narrowing from both edges instead of sloping down to one side.
 */
export function FunnelShape({
  stages,
  height = 168,
  format = defaultFormat,
  unit = "orang",
}: {
  stages: FunnelStage[];
  height?: number;
  format?: (v: number) => string;
  /** Noun for the drop-off line, e.g. "pendaftar". */
  unit?: string;
}) {
  const [active, setActive] = useState<number | null>(null);
  if (stages.length === 0) return null;

  const first = stages[0]?.value || 1;
  const n = stages.length;
  const cols = { "--cols": `repeat(${String(n)}, minmax(0, 1fr))` } as CSSProperties;
  const share = (i: number) => Math.round(((stages[i]?.value ?? 0) / first) * 100);

  return (
    <div className="-mx-1 overflow-x-auto px-1">
      <div className="flex min-w-120 flex-col gap-2" onMouseLeave={() => setActive(null)}>
        <ol className="grid grid-cols-(--cols)" style={cols} aria-hidden>
          {stages.map((s, i) => (
            <li
              key={s.label}
              className={cn(
                "px-2 text-sm font-semibold tabular transition-colors",
                active !== null && active !== i ? "text-faint-foreground" : "text-foreground",
              )}
            >
              {format(s.value)}
            </li>
          ))}
        </ol>
        <div className="relative h-(--h)" style={{ "--h": `${String(height)}px` } as CSSProperties}>
          <svg
            viewBox={`0 0 ${String(n * 100)} 100`}
            preserveAspectRatio="none"
            className="absolute inset-0 size-full overflow-visible"
            aria-hidden
          >
            {stages.map((s, i) => (
              <path
                key={s.label}
                d={buildFunnelPath(stages, first, i)}
                className={cn(
                  "transition-colors duration-200",
                  active === i
                    ? "fill-primary"
                    : active === null
                      ? "fill-primary/20"
                      : "fill-primary/8",
                )}
              />
            ))}
            {stages.slice(1).map((s, i) => (
              <line
                key={s.label}
                x1={(i + 1) * 100}
                x2={(i + 1) * 100}
                y1={0}
                y2={100}
                vectorEffect="non-scaling-stroke"
                className="stroke-card"
                strokeWidth={2}
              />
            ))}
          </svg>
          <ol className="absolute inset-0 grid grid-cols-(--cols)" style={cols}>
            {stages.map((s, i) => (
              <li key={s.label} className="flex">
                <button
                  type="button"
                  onMouseEnter={() => setActive(i)}
                  onFocus={() => setActive(i)}
                  onBlur={() => setActive(null)}
                  aria-label={`${s.label}: ${format(s.value)}, ${String(share(i))}% dari tahap pertama`}
                  className={cn(
                    "grid flex-1 place-items-center rounded-lg text-xs font-medium tabular transition-colors outline-none focus-visible:shadow-focus",
                    active === i ? "text-primary-foreground" : "text-primary-ink",
                  )}
                >
                  {share(i)}%
                </button>
              </li>
            ))}
          </ol>
        </div>
        <ol className="grid grid-cols-(--cols)" style={cols} aria-hidden>
          {stages.map((s, i) => {
            const prev = stages[i - 1];
            return (
              <li key={s.label} className="flex min-w-0 flex-col gap-0.5 px-2">
                <span
                  className={cn(
                    "truncate text-xs transition-colors",
                    active === i ? "text-foreground" : "text-muted-foreground",
                  )}
                >
                  {s.label}
                </span>
                <span
                  className={cn(
                    "truncate text-xs text-faint-foreground tabular transition-opacity",
                    active === i && i > 0 ? "opacity-100" : "opacity-0",
                  )}
                >
                  {prev ? `${format(prev.value - s.value)} ${unit} gugur` : "\u00a0"}
                </span>
              </li>
            );
          })}
        </ol>
      </div>
    </div>
  );
}
