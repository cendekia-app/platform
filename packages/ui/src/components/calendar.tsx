import { m } from "@cendekia/i18n/messages";
import { ChevronLeftIcon, ChevronRightIcon } from "@heroicons/react/20/solid";
import { type KeyboardEvent, useEffect, useRef, useState } from "react";

import { longDate, MONTHS, monthGrid, parts, shift, WEEKDAYS, weekday } from "../lib/calendar";
import { cn } from "../lib/utils";

export type CalendarProps = {
  /** Single date, or the first end of a range when `range` is set. */
  value?: string;
  end?: string;
  range?: boolean;
  onSelect: (date: string) => void;
  min?: string;
  max?: string;
  today: string;
  className?: string;
  /** Let a constrained parent narrow the columns without reducing the date buttons' height. */
  fitWidth?: boolean;
};

const KEY_MOVES: Record<string, { days?: number; months?: number }> = {
  ArrowLeft: { days: -1 },
  ArrowRight: { days: 1 },
  ArrowUp: { days: -7 },
  ArrowDown: { days: 7 },
  PageUp: { months: -1 },
  PageDown: { months: 1 },
};

function keyMove(key: string, focus: string) {
  if (key === "Home") return { days: -weekday(focus) };
  if (key === "End") return { days: 6 - weekday(focus) };
  return KEY_MOVES[key];
}

type Band = "between" | "start" | "end" | null;

/** Where a day sits in a picked range, for the tint behind it. */
function bandOf(date: string, lo: string | undefined, hi: string | undefined): Band {
  if (!lo || !hi) return null;
  if (date === lo) return "start";
  if (date === hi) return "end";
  return date > lo && date < hi ? "between" : null;
}

const BAND: Record<Exclude<Band, null>, string> = {
  between: "bg-primary-soft",
  start: "rounded-l-md bg-primary-soft",
  end: "rounded-r-md bg-primary-soft",
};

function Day({
  date,
  inMonth,
  focused,
  picked,
  today,
  disabled,
  band,
  fitWidth,
  onKeyDown,
  onPick,
}: {
  date: string;
  inMonth: boolean;
  focused: boolean;
  picked: boolean;
  today: boolean;
  disabled: boolean;
  band: Band;
  fitWidth: boolean;
  onKeyDown: (e: KeyboardEvent) => void;
  onPick: () => void;
}) {
  return (
    <div className={cn("flex justify-center", fitWidth && "min-w-0", band && BAND[band])}>
      <button
        type="button"
        data-date={date}
        tabIndex={focused ? 0 : -1}
        disabled={disabled}
        aria-label={longDate(date)}
        aria-current={today ? "date" : undefined}
        aria-pressed={picked}
        onKeyDown={onKeyDown}
        onClick={onPick}
        className={cn(
          "grid size-9 place-items-center rounded-md text-sm tabular transition-colors outline-none focus-visible:shadow-focus disabled:pointer-events-none disabled:opacity-30",
          fitWidth && "max-w-full",
          picked
            ? "bg-primary font-semibold text-primary-foreground shadow-control"
            : "hover:bg-subtle",
          !inMonth && !picked && "text-faint-foreground",
          today && !picked && "font-semibold text-primary-ink ring-1 ring-primary/40",
        )}
      >
        {parts(date).d}
      </button>
    </div>
  );
}

const navButton =
  "grid size-8 place-items-center rounded-md text-muted-foreground outline-none hover:bg-subtle hover:text-foreground focus-visible:shadow-focus [&_svg]:size-4";

/**
 * Month grid, Monday first, Indonesian names. Arrow keys move a day or a week, PageUp and PageDown a month, Home and
 * End the week's ends, Enter picks. Today carries a ring; the chosen day is filled; a range tints the days between.
 */
export function Calendar({
  value,
  end,
  range,
  onSelect,
  min,
  max,
  today,
  className,
  fitWidth = false,
}: CalendarProps) {
  // The roving focus always rests on a day that can be picked, since a disabled button cannot take focus.
  const within = (d: string) => (min && d < min ? min : max && d > max ? max : d);
  const [focus, setFocus] = useState(() => within(value ?? today));
  const { y, m: month } = parts(focus);
  const ref = useRef<HTMLDivElement>(null);
  const moved = useRef(false);
  useEffect(() => {
    if (!moved.current) return;
    // Only a key move takes focus; a later month click leaves it on the button that was pressed.
    moved.current = false;
    ref.current?.querySelector<HTMLButtonElement>(`[data-date="${focus}"]`)?.focus();
  }, [focus]);
  const onKey = (e: KeyboardEvent) => {
    const by = keyMove(e.key, focus);
    if (!by) return;
    e.preventDefault();
    const kept = within(shift(focus, by));
    if (kept === focus) return;
    moved.current = true;
    setFocus(kept);
  };
  const both = range && value && end;
  const lo = both ? (value < end ? value : end) : undefined;
  const hi = both ? (value < end ? end : value) : undefined;
  const title = `${MONTHS[month]} ${y}`;
  return (
    <div ref={ref} className={cn("w-72 select-none", fitWidth && "max-w-full", className)}>
      <div className="flex items-center justify-between pb-2">
        <button
          type="button"
          aria-label={m.calendar_previous_month()}
          onClick={() => setFocus(within(shift(focus, { months: -1 })))}
          className={navButton}
        >
          <ChevronLeftIcon />
        </button>
        <span className="text-sm font-semibold" aria-live="polite">
          {title}
        </span>
        <button
          type="button"
          aria-label={m.calendar_next_month()}
          onClick={() => setFocus(within(shift(focus, { months: 1 })))}
          className={navButton}
        >
          <ChevronRightIcon />
        </button>
      </div>
      <fieldset className={cn("grid grid-cols-7 gap-y-0.5", fitWidth && "min-w-0")}>
        <legend className="sr-only">{title}</legend>
        {WEEKDAYS.map((w) => (
          <div
            key={w}
            aria-hidden
            className={cn(
              "pb-1 text-center text-xs font-medium text-faint-foreground",
              fitWidth && "self-end leading-tight wrap-anywhere",
            )}
          >
            {w}
          </div>
        ))}
        {monthGrid(y, month).map(({ date, inMonth }) => (
          <Day
            key={date}
            date={date}
            inMonth={inMonth}
            focused={date === focus}
            picked={date === value || (!!range && date === end)}
            today={date === today}
            disabled={(!!min && date < min) || (!!max && date > max)}
            band={bandOf(date, lo, hi)}
            fitWidth={fitWidth}
            onKeyDown={onKey}
            onPick={() => {
              setFocus(date);
              onSelect(date);
            }}
          />
        ))}
      </fieldset>
    </div>
  );
}
