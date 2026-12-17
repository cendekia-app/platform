import type { CSSProperties, ReactNode } from "react";

import { cn } from "../lib/utils";

export type Slot = {
  title: string;
  sub?: string;
  tone?: "blue" | "teal" | "amber" | "violet" | "pink" | "green" | "orange" | "muted";
};

const TONE: Record<NonNullable<Slot["tone"]>, string> = {
  blue: "bg-tone-blue-soft text-tone-blue-ink",
  teal: "bg-tone-teal-soft text-tone-teal-ink",
  amber: "bg-tone-amber-soft text-tone-amber-ink",
  violet: "bg-tone-violet-soft text-tone-violet-ink",
  pink: "bg-tone-pink-soft text-tone-pink-ink",
  green: "bg-tone-green-soft text-tone-green-ink",
  orange: "bg-tone-orange-soft text-tone-orange-ink",
  muted: "bg-subtle text-muted-foreground",
};

/**
 * Timetable: periods down, days across. Each slot is a soft tile named in words, so the grid reads in black and
 * white; the tone only groups subjects. `now` outlines the running period; the grid scrolls sideways on phones.
 */
export function WeekGrid({
  days,
  periods,
  slots,
  now,
  today,
}: {
  days: string[];
  periods: { time: string; label?: string; break?: boolean }[];
  slots: (Slot | null)[][];
  now?: [number, number];
  today?: number;
}) {
  return (
    <section
      className="overflow-x-auto rounded-lg p-2 outline-none focus-visible:ring-2 focus-visible:ring-ring"
      aria-label="Jadwal, geser ke samping bila perlu"
    >
      <table
        aria-label="Jadwal"
        className="grid grid-cols-week gap-1.5"
        style={{ "--cols": days.length } as CSSProperties}
      >
        <thead className="contents">
          <tr className="contents">
            <th>
              <span className="sr-only">Jam</span>
            </th>
            {days.map((d, i) => (
              <th
                key={d}
                scope="col"
                className={cn(
                  "rounded-md px-2.5 py-2 text-left text-sm font-medium",
                  i === today
                    ? "bg-primary text-primary-foreground"
                    : "bg-subtle text-muted-foreground",
                )}
              >
                {d}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="contents">
          {periods.map((p, pi) => (
            <tr key={p.time} className="contents">
              <th
                scope="row"
                className="flex flex-col justify-center px-1 text-left text-xs font-normal text-muted-foreground tabular"
              >
                <span className="font-medium text-foreground">{p.time}</span>
                {p.label}
              </th>
              {p.break ? (
                <td className="col-span-n flex items-center justify-center rounded-md bg-hatch py-1.5 text-xs text-faint-foreground">
                  {p.label ?? "Istirahat"}
                </td>
              ) : (
                days.map((d, di) => {
                  const s = slots[pi]?.[di];
                  const live = now?.[0] === pi && now?.[1] === di;
                  return (
                    <td
                      key={d}
                      className={cn(
                        "relative min-h-14 rounded-md px-2.5 py-2 text-sm",
                        s ? TONE[s.tone ?? "muted"] : "border border-dashed border-border",
                        live && "ring-2 ring-primary ring-offset-2 ring-offset-card",
                      )}
                    >
                      {s && (
                        <>
                          <span className="block truncate font-medium">{s.title}</span>
                          {s.sub &&
                            s.sub.split(" · ").map((x) => (
                              <span key={x} className="block truncate text-xs">
                                {x}
                              </span>
                            ))}
                        </>
                      )}
                      {live && (
                        <>
                          <span
                            className="absolute top-1.5 right-1.5 size-1.5 rounded-full bg-primary"
                            aria-hidden
                          />
                          <span className="sr-only">, sedang berlangsung</span>
                        </>
                      )}
                    </td>
                  );
                })
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

/** Legend for a timetable: the subject groups and what they mean. */
export function SlotLegend({ items }: { items: [string, NonNullable<Slot["tone"]>][] }): ReactNode {
  return (
    <div className="flex flex-wrap gap-2 px-5 pb-4 text-xs">
      {items.map(([l, t]) => (
        <span key={l} className={cn("rounded-md px-2 py-1 font-medium", TONE[t])}>
          {l}
        </span>
      ))}
    </div>
  );
}
