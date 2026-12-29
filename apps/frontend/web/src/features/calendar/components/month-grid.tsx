import { formatHijri } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { longDate, parts, shift, weekdayNames } from "@cendekia/ui/lib/calendar";
import { cn } from "@cendekia/ui/lib/utils";
import { type KeyboardEvent, useRef } from "react";

import type { HijriOf } from "~/lib/hijri";

import { weeksOf, within, type Entry, type Month } from "../model/school-calendar";
import { kindLook } from "./entry-kind";

const LINES = 3;
const moves: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 };

/** One month at a glance. Lines with titles when there is room, dots when there is not; a day opens its own list. */
export function MonthGrid({
  month,
  entries,
  isSchoolDay,
  today,
  picked,
  hijriOf,
  onPick,
}: {
  month: Month;
  entries: readonly Entry[];
  /** Whether a day belongs to the school week in force on it. */
  isSchoolDay: (day: string) => boolean;
  today: string;
  picked: string | null;
  hijriOf: HijriOf;
  onPick: (day: string) => void;
}) {
  const table = useRef<HTMLTableElement>(null);
  const weeks = weeksOf(month);
  const shown = new Set(weeks.flat().map(({ date }) => date));
  // One day takes the Tab key; the arrows reach the others.
  const entrance = [picked, today].find((day) => day && shown.has(day)) ?? `${month}-01`;
  const move = (event: KeyboardEvent, date: string) => {
    const days = moves[event.key];
    if (!days) return;
    event.preventDefault();
    table.current?.querySelector<HTMLElement>(`[data-day="${shift(date, { days })}"]`)?.focus();
  };
  return (
    <table ref={table} className="w-full table-fixed border-collapse">
      <thead>
        <tr>
          {weekdayNames().map((name) => (
            <th key={name} scope="col" className="pb-2 text-xs font-medium text-muted-foreground">
              {name}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {weeks.map((week) => (
          <tr key={week[0]?.date}>
            {week.map(({ date, inMonth }) => (
              <td key={date} className="border-t p-0 align-top @lg:border-l @lg:first:border-l-0">
                <Day
                  date={date}
                  entries={within(entries, date, date)}
                  faded={!inMonth}
                  schoolDay={isSchoolDay(date)}
                  today={date === today}
                  picked={date === picked}
                  hijri={hijriOf(date)}
                  tabIndex={date === entrance ? 0 : -1}
                  onKeyDown={(event) => move(event, date)}
                  onClick={() => onPick(date)}
                />
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Day({
  date,
  entries,
  faded,
  schoolDay,
  today,
  picked,
  hijri,
  ...button
}: {
  date: string;
  entries: Entry[];
  faded: boolean;
  schoolDay: boolean;
  today: boolean;
  picked: boolean;
  hijri: ReturnType<HijriOf>;
  tabIndex: number;
  onKeyDown: (event: KeyboardEvent) => void;
  onClick: () => void;
}) {
  const off = entries.some(({ kind }) => kind === "holiday");
  const over = entries.length - LINES;
  const name = [longDate(date), hijri && formatHijri(hijri)].filter(Boolean).join(", ");
  return (
    <button
      type="button"
      data-day={date}
      aria-current={today ? "date" : undefined}
      aria-pressed={picked}
      className={cn(
        "relative flex min-h-13 w-full flex-col items-center gap-1 p-1 text-left transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus @lg:min-h-24 @lg:items-stretch @lg:p-1.5",
        !schoolDay && "bg-subtle/60",
        picked && "bg-primary-soft hover:bg-primary-soft",
      )}
      {...button}
    >
      <span className="sr-only">
        {entries.length ? m.cal_day_label({ date: name, count: entries.length }) : name}
      </span>
      <span
        aria-hidden
        className={cn("flex items-center justify-between gap-1 @max-lg:flex-col @max-lg:gap-0")}
      >
        <span
          className={cn(
            "grid size-7 place-items-center rounded-full text-sm tabular",
            (faded || !schoolDay) && "text-muted-foreground",
            off && !faded && "font-medium text-destructive-ink",
            today && "bg-primary font-semibold text-primary-foreground",
          )}
        >
          {parts(date).d}
        </span>
        {hijri && <HijriDay day={hijri.day} />}
      </span>
      <span aria-hidden className="flex gap-0.5 @lg:hidden">
        {entries.slice(0, LINES).map(({ key, kind }) => (
          <span
            key={key}
            className={cn(
              "size-1.5 rounded-full",
              faded ? "bg-muted-foreground/50" : kindLook[kind].dot,
            )}
          />
        ))}
      </span>
      <span aria-hidden className="hidden min-w-0 flex-col gap-0.5 @lg:flex">
        {entries.slice(0, over > 0 ? LINES - 1 : LINES).map(({ key, kind, title }) => (
          <span
            key={key}
            className={cn(
              "truncate rounded-sm px-1.5 py-0.5 text-xs",
              faded ? "text-muted-foreground" : kindLook[kind].line,
            )}
          >
            {title}
          </span>
        ))}
        {over > 0 && (
          <span className="px-1.5 text-xs text-muted-foreground">
            {m.cal_more({ count: over + 1 })}
          </span>
        )}
      </span>
    </button>
  );
}

/** The day of the Hijri month, small beside the day people plan by. The hidden name of the button says it in full. */
const HijriDay = ({ day }: { day: number }) => (
  <span className="text-xs leading-none text-muted-foreground tabular">{day}</span>
);
