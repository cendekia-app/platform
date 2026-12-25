import { m } from "@cendekia/i18n/messages";
import { ChevronDownIcon, ChevronLeftIcon, ChevronRightIcon } from "@heroicons/react/20/solid";
import { type KeyboardEvent, useEffect, useRef, useState } from "react";

import {
  longDate,
  monthNames,
  monthGrid,
  parts,
  shift,
  weekdayNames,
  weekday,
} from "../lib/calendar";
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

type View = "days" | "months" | "years";
const YEARS = 12;

/** The twelve months of a year, or twelve years around one, for a date that is far from the month on screen. */
function Jump({
  view,
  focus,
  min,
  max,
  onPick,
}: {
  view: Exclude<View, "days">;
  focus: string;
  min?: string;
  max?: string;
  onPick: (date: string) => void;
}) {
  const { y, m: month } = parts(focus);
  const first = y - (y % YEARS);
  const cells = Array.from({ length: YEARS }, (_, i) => {
    const year = view === "years" ? first + i : y;
    const key = view === "years" ? String(year) : `${y}-${String(i + 1).padStart(2, "0")}`;
    return {
      key,
      text: view === "years" ? key : monthNames()[i],
      name: view === "years" ? key : `${monthNames()[i]} ${y}`,
      months: view === "years" ? (year - y) * 12 : i - month,
    };
  });
  return (
    <div className="grid h-62 grid-cols-3 gap-1.5">
      {cells.map(({ key, text, name, months }) => (
        <button
          key={key}
          type="button"
          aria-label={name}
          aria-pressed={months === 0}
          disabled={
            (!!min && key < min.slice(0, key.length)) || (!!max && key > max.slice(0, key.length))
          }
          onClick={() => onPick(shift(focus, { months }))}
          className={cn(
            "rounded-md text-sm tabular transition-colors outline-none focus-visible:shadow-focus disabled:pointer-events-none disabled:opacity-30",
            months === 0
              ? "bg-primary font-semibold text-primary-foreground shadow-control"
              : "hover:bg-subtle",
          )}
        >
          {text}
        </button>
      ))}
    </div>
  );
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

/** The name of the period on screen, which opens a wider one, between the steps back and forward. */
function Heading({
  view,
  title,
  onStep,
  onZoomOut,
}: {
  view: View;
  title: string;
  onStep: (way: 1 | -1) => void;
  onZoomOut: () => void;
}) {
  const [previous, next] = {
    days: [m.calendar_previous_month(), m.calendar_next_month()],
    months: [m.calendar_previous_year(), m.calendar_next_year()],
    years: [m.calendar_previous_years(), m.calendar_next_years()],
  }[view];
  return (
    <div className="flex items-center justify-between pb-2">
      <button type="button" aria-label={previous} onClick={() => onStep(-1)} className={navButton}>
        <ChevronLeftIcon />
      </button>
      {view === "years" ? (
        <span className="text-sm font-semibold tabular" aria-live="polite">
          {title}
        </span>
      ) : (
        <button
          type="button"
          onClick={onZoomOut}
          className="flex h-8 items-center gap-1 rounded-md pr-1.5 pl-2.5 text-sm font-semibold outline-none hover:bg-subtle focus-visible:shadow-focus"
        >
          <span className="tabular" aria-live="polite">
            {title}
          </span>
          <span className="sr-only">
            {view === "days" ? m.calendar_pick_month() : m.calendar_pick_year()}
          </span>
          <ChevronDownIcon className="size-4 text-faint-foreground" aria-hidden />
        </button>
      )}
      <button type="button" aria-label={next} onClick={() => onStep(1)} className={navButton}>
        <ChevronRightIcon />
      </button>
    </div>
  );
}

/**
 * Month grid, Monday first, Indonesian names. Arrow keys move a day or a week, PageUp and PageDown a month, Home and
 * End the week's ends, Enter picks. The title opens the months, then the years, to reach a distant date. Today carries a ring; the chosen day is filled; a range tints the days between.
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
  const [view, setView] = useState<View>("days");
  const { y, m: month } = parts(focus);
  const ref = useRef<HTMLDivElement>(null);
  const moved = useRef(false);
  const switched = useRef(false);
  useEffect(() => {
    if (!moved.current) return;
    // Only a key move takes focus; a later month click leaves it on the button that was pressed.
    moved.current = false;
    ref.current?.querySelector<HTMLButtonElement>(`[data-date="${focus}"]`)?.focus();
  }, [focus]);
  const show = (next: View) => {
    setView(next);
    switched.current = true;
  };
  useEffect(() => {
    if (!switched.current) return;
    switched.current = false;
    // The button that was pressed is gone, so focus moves to what is chosen in the new view.
    ref.current
      ?.querySelector<HTMLButtonElement>(
        view === "days" ? "[data-date][tabindex='0']" : "[aria-pressed='true']",
      )
      ?.focus();
  }, [view]);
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
  const decade = y - (y % YEARS);
  const title = {
    days: `${monthNames()[month]} ${y}`,
    months: String(y),
    years: `${decade}–${decade + YEARS - 1}`,
  }[view];
  const step = { days: 1, months: 12, years: 12 * YEARS }[view];
  return (
    <div ref={ref} className={cn("w-72 select-none", fitWidth && "max-w-full", className)}>
      <Heading
        view={view}
        title={title}
        onStep={(way) => setFocus(within(shift(focus, { months: way * step })))}
        onZoomOut={() => show(view === "days" ? "months" : "years")}
      />
      {view === "days" ? (
        <fieldset className={cn("grid grid-cols-7 gap-y-0.5", fitWidth && "min-w-0")}>
          <legend className="sr-only">{title}</legend>
          {weekdayNames().map((w) => (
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
      ) : (
        <Jump
          view={view}
          focus={focus}
          min={min}
          max={max}
          onPick={(date) => {
            setFocus(within(date));
            show(view === "years" ? "months" : "days");
          }}
        />
      )}
    </div>
  );
}
