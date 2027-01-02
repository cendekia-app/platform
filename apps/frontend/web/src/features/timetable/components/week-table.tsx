import type { SchoolDay, Timetable } from "@cendekia/api-client/academic";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Segmented } from "@cendekia/ui/components/segmented";
import { cn } from "@cendekia/ui/lib/utils";
import { useState, type ReactNode } from "react";

import { useMediaQuery } from "~/hooks/use-media-query";
import { dayName } from "~/lib/week";

import { shown } from "../model/hours";
import {
  gridRows,
  lessonsIn,
  ownTime,
  slot,
  type Lesson,
  type Tile,
  type Tiles,
  type Tone,
} from "../model/schedule";

const colours: Record<Tone, string> = {
  blue: "bg-tone-blue-soft text-tone-blue-ink",
  teal: "bg-tone-teal-soft text-tone-teal-ink",
  amber: "bg-tone-amber-soft text-tone-amber-ink",
  violet: "bg-tone-violet-soft text-tone-violet-ink",
  pink: "bg-tone-pink-soft text-tone-pink-ink",
  green: "bg-tone-green-soft text-tone-green-ink",
  orange: "bg-tone-orange-soft text-tone-orange-ink",
};
export const tileClass = (tone: Tone | undefined) =>
  tone ? colours[tone] : "border border-dashed border-border text-faint-foreground";

export type Cell = { key: string; day: SchoolDay; hour: Lesson; tiles: readonly Tile[] };

const todayNumber = () => new Date(formatIsoDate(new Date())).getUTCDay() || 7;

/**
 * The week with lessons down and days across; on a phone one day at a time, with its breaks. `render` turns a lesson
 * hour into something to press, which the editor needs.
 */
export function WeekTable({
  timetable,
  tiles,
  render,
}: {
  timetable: Timetable;
  tiles: Tiles;
  render?: (cell: Cell) => ReactNode;
}) {
  const wide = useMediaQuery("(min-width: 64rem)");
  const days = timetable.hours.days;
  const [today] = useState(todayNumber);
  const show = render ?? ((cell: Cell) => <TileView tiles={cell.tiles} />);
  return wide ? (
    <Grid timetable={timetable} days={days} tiles={tiles} today={today} show={show} />
  ) : (
    <DayList days={days} tiles={tiles} today={today} show={show} />
  );
}

type Shared = {
  days: readonly SchoolDay[];
  tiles: Tiles;
  today: number;
  show: (cell: Cell) => ReactNode;
};

function Grid({ timetable, days, tiles, today, show }: Shared & { timetable: Timetable }) {
  return (
    <div className="overflow-x-auto p-4">
      <table className="w-full table-fixed border-separate border-spacing-1.5 text-sm">
        <thead>
          <tr>
            <th scope="col" className="w-24">
              <span className="sr-only">{m.tt_hour_column()}</span>
            </th>
            {days.map(({ weekday }) => (
              <th
                key={weekday}
                scope="col"
                {...(weekday === today ? { "aria-current": "date" as const } : {})}
                className={cn(
                  "rounded-md px-2.5 py-2 text-left font-medium",
                  weekday === today
                    ? "bg-primary-soft text-primary-ink"
                    : "bg-subtle text-muted-foreground",
                )}
              >
                {dayName(weekday)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {gridRows(timetable).map((row) => (
            <tr key={row.number}>
              <th scope="row" className="px-1 text-left font-normal">
                <span className="block font-medium">
                  {m.tt_hour({ number: formatNumber(row.number) })}
                </span>
                <span className="block text-xs text-muted-foreground tabular">
                  {shown(row.startsAt)}–{shown(row.endsAt)}
                </span>
              </th>
              {days.map((day) => {
                const hour = lessonsIn(day.hours).find(({ number }) => number === row.number);
                const key = slot(day.weekday, row.number);
                return (
                  <td key={key} className="h-16 align-top">
                    {hour && (
                      <div className="flex h-full flex-col gap-0.5">
                        {show({ key, day, hour, tiles: tiles.get(key) ?? [] })}
                        {ownTime(hour, row) && (
                          <span className="px-1 text-xs text-muted-foreground tabular">
                            {shown(hour.startsAt)}–{shown(hour.endsAt)}
                          </span>
                        )}
                      </div>
                    )}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function DayList({ days, tiles, today, show }: Shared) {
  const [picked, pick] = useState(today);
  const day = days.find(({ weekday }) => weekday === picked) ?? days[0];
  if (!day) return null;
  return (
    <div className="flex flex-col gap-3 p-4">
      <Segmented
        label={m.tt_day()}
        value={String(day.weekday)}
        onChange={(value) => pick(Number(value))}
        options={days.map(({ weekday }) => ({
          value: String(weekday),
          label: dayName(weekday),
        }))}
      />
      <ol className="flex flex-col gap-2 text-sm" aria-label={dayName(day.weekday)}>
        {day.hours.map((hour) => (
          <li key={hour.startsAt} className="flex items-center gap-3">
            <span className="w-14 shrink-0 text-muted-foreground tabular">
              <span className="block text-foreground">{shown(hour.startsAt)}</span>
              <span className="block text-xs">{shown(hour.endsAt)}</span>
            </span>
            {hour.number === undefined ? (
              <span className="flex-1 rounded-md bg-subtle px-3 py-2 text-muted-foreground">
                {hour.label}
              </span>
            ) : (
              <span className="min-w-0 flex-1">
                {show({
                  key: slot(day.weekday, hour.number),
                  day,
                  hour: { ...hour, number: hour.number },
                  tiles: tiles.get(slot(day.weekday, hour.number)) ?? [],
                })}
              </span>
            )}
          </li>
        ))}
      </ol>
    </div>
  );
}

export function TileText({ tile }: { tile: Tile }) {
  return (
    <>
      <span className="line-clamp-2 font-medium" title={tile.title}>
        {tile.title}
      </span>
      <span className="block truncate text-xs" title={tile.sub}>
        {tile.sub}
      </span>
    </>
  );
}

function TileView({ tiles }: { tiles: readonly Tile[] }) {
  if (!tiles.length)
    return (
      <div className={cn("min-h-14 flex-1 rounded-md px-2.5 py-2", tileClass(undefined))}>
        <span className="sr-only">{m.tt_free()}</span>
      </div>
    );
  return (
    <>
      {tiles.map((tile) => (
        <div
          key={`${tile.title} ${tile.sub}`}
          className={cn("min-h-14 flex-1 rounded-md px-2.5 py-2", tileClass(tile.tone))}
        >
          <TileText tile={tile} />
        </div>
      ))}
    </>
  );
}
