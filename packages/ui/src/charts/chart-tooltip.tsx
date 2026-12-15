import type { CSSProperties, ReactNode } from "react";
import type { TooltipPayload } from "recharts";

export type ChartTooltipProps = {
  active?: boolean;
  payload?: TooltipPayload;
  label?: ReactNode;
  format: (v: number) => string;
  names?: Record<string, string>;
};

/** One tooltip for every Recharts chart: white card, the label on top, a coloured mark per series. */
export function ChartTooltip({ active, payload, label, format, names }: ChartTooltipProps) {
  const shown = active && payload?.length ? payload : undefined;
  // The live region stays mounted so a screen reader hears each new reading, not only the first one.
  return (
    <output aria-live="polite">
      {shown && (
        <div className="min-w-40 rounded-md bg-popover px-3 py-2.5 text-sm shadow-pop ring-hairline">
          {label !== undefined && (
            <div className="mb-1.5 text-xs text-muted-foreground">{label}</div>
          )}
          {shown.map((p) => (
            <div key={String(p.dataKey)} className="flex items-center gap-2 py-0.5">
              <span
                className="h-3 w-1 rounded-full bg-(--dot)"
                style={{ "--dot": p.color ?? p.stroke } as CSSProperties}
              />
              <span className="flex-1 text-muted-foreground">
                {names?.[String(p.dataKey)] ?? p.name}
              </span>
              <span className="tabular pl-3 font-semibold">{format(Number(p.value))}</span>
            </div>
          ))}
        </div>
      )}
    </output>
  );
}
