import type { SchoolEvent } from "@cendekia/api-client/roster";
import { formatHijri, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { isDate, longDate, weekday } from "@cendekia/ui/lib/calendar";
import { CalendarBlankIcon, CaretLeftIcon, CaretRightIcon, PlusIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { parseAsString, useQueryStates } from "nuqs";
import { type ComponentProps, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PageMessage } from "~/components/states/page-message";
import { useHijri } from "~/hooks/use-hijri";
import { useNow } from "~/hooks/use-now";

import { eventsKey, useCalendar } from "../hooks/calendar-api";
import {
  hijriMonths,
  isMonth,
  monthOf,
  monthSpan,
  monthTitle,
  moveMonth,
  weeksOf,
  within,
  type Month,
} from "../model/school-calendar";
import { EntryList } from "./entry-list";
import { EventSheet } from "./event-sheet";
import { MonthGrid } from "./month-grid";

type Can = { write: boolean; holidays: boolean };

/** The school's month: events, days off and semesters on one page (spec 0007, FR-075). */
export function CalendarPage({ unit, can }: { unit: string | null; can: Can }) {
  if (unit) return <SchoolCalendar unit={unit} can={can} />;
  return (
    <Page>
      <PageHeader title={m.nav_calendar()} />
      <Block>
        <PageMessage>{m.cal_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

/** The month and the day on screen live in the address, so a link opens the same page. */
function useShownDays(today: string) {
  const [shown, show] = useQueryStates({ month: parseAsString, day: parseAsString });
  const day = shown.day && isDate(shown.day) ? shown.day : null;
  const month: Month = shown.month && isMonth(shown.month) ? shown.month : monthOf(day ?? today);
  return {
    day,
    month,
    toMonth: (next: Month | null) => void show({ month: next, day: null }),
    toDay: (next: string | null) => void show({ month: monthOf(next ?? `${month}-01`), day: next }),
  };
}

function SchoolCalendar({ unit, can }: { unit: string; can: Can }) {
  const client = useQueryClient();
  const today = formatIsoDate(useNow());
  const { day, month, toMonth, toDay } = useShownDays(today);
  const hijriOf = useHijri(unit);
  const [open, setOpen] = useState<"new" | SchoolEvent>();
  const grid = weeksOf(month).flat();
  const calendar = useCalendar(unit, grid[0]!.date, grid.at(-1)!.date);
  const entries = calendar.data?.entries ?? [];
  const span = day ? { from: day, through: day } : monthSpan(month);
  const listed = within(entries, span.from, span.through);
  const refresh = () => client.invalidateQueries({ queryKey: eventsKey(unit) });
  const finish = (message: string) => {
    setOpen(undefined);
    toast.success(message);
    void refresh();
  };
  const add = can.write && (
    <Button variant="primary" onClick={() => setOpen("new")}>
      <PlusIcon aria-hidden />
      {m.cal_add()}
    </Button>
  );
  return (
    <Page>
      <PageHeader
        title={m.nav_calendar()}
        actions={add && <span className="contents max-sm:hidden">{add}</span>}
      />
      <Block className="grid items-start gap-3 @4xl:grid-cols-[minmax(0,1fr)_20rem]">
        <Card>
          <MonthBar month={month} hijri={hijriMonths(month, hijriOf)} onMove={toMonth} />
          <div className="@container px-2 pb-2 sm:px-4 sm:pb-4">
            <MonthGrid
              month={month}
              entries={entries}
              isSchoolDay={(date) => {
                // Every day looks open while the school week is unknown.
                const week = calendar.data?.weekdays(date) ?? [];
                return !week.length || week.includes(weekday(date) + 1);
              }}
              today={today}
              picked={day}
              hijriOf={hijriOf}
              onPick={(date) => toDay(date === day ? null : date)}
            />
          </div>
        </Card>
        <DayList
          day={day}
          month={month}
          hijriOf={hijriOf}
          calendar={calendar}
          listed={listed}
          onMonth={() => toDay(null)}
          onOpen={can.write ? ({ event }) => event && setOpen(event) : undefined}
          canSetHolidays={can.holidays}
        />
      </Block>
      {add && <ActionDock>{add}</ActionDock>}
      {open && (
        <EventSheet
          unit={unit}
          event={open === "new" ? undefined : open}
          day={day ?? (monthOf(today) === month ? today : `${month}-01`)}
          onSaved={(saved) => {
            toMonth(monthOf(saved.startsOn));
            finish(m.cal_saved());
          }}
          onRemoved={() => finish(m.cal_removed())}
          onClose={() => {
            setOpen(undefined);
            void refresh();
          }}
        />
      )}
    </Page>
  );
}

/** What happens in the month, or on the day picked in the grid. */
function DayList({
  day,
  month,
  hijriOf,
  calendar,
  listed,
  onMonth,
  onOpen,
  canSetHolidays,
}: {
  /** The picked day; without one the list covers the month. */
  day: string | null;
  month: Month;
  hijriOf: ReturnType<typeof useHijri>;
  calendar: ReturnType<typeof useCalendar>;
  listed: ReturnType<typeof within>;
  /** Back to the whole month while one day is picked. */
  onMonth: () => void;
  onOpen: ComponentProps<typeof EntryList>["onOpen"];
  canSetHolidays: boolean;
}) {
  const hijri = day && hijriOf(day);
  return (
    <Card>
      <div className="flex min-h-14 items-center gap-2 border-b px-4 py-2">
        <h2 aria-live="polite" className="flex-1 font-semibold">
          {day ? longDate(day) : monthTitle(month)}
          {hijri && (
            <span className="block text-sm font-normal text-muted-foreground">
              {formatHijri(hijri)}
            </span>
          )}
        </h2>
        {day && (
          <Button variant="ghost" onClick={onMonth}>
            {m.cal_month_view()}
          </Button>
        )}
      </div>
      <ListState
        query={calendar}
        explain={errorMessage}
        empty={
          calendar.data && !listed.length ? (
            <EmptyState
              icon={<CalendarBlankIcon />}
              title={day ? m.cal_empty_day() : m.cal_empty_month()}
            />
          ) : undefined
        }
      >
        {() => <EntryList entries={listed} onOpen={onOpen} />}
      </ListState>
      {canSetHolidays && calendar.data?.holidays.length === 0 && (
        <CardFooter actions className="justify-between">
          {m.cal_no_holidays()}
          <Button asChild>
            <Link
              to="/configuration/policies"
              search={(kept) => ({ ...kept, topik: "attendance" })}
            >
              {m.cal_set_holidays()}
            </Link>
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}

function MonthBar({
  month,
  hijri,
  onMove,
}: {
  month: Month;
  /** The Hijri months it touches, empty when the school shows none. */
  hijri: string;
  onMove: (month: Month | null) => void;
}) {
  return (
    <div className="flex items-center gap-1 p-4">
      <h2 aria-live="polite" className="flex-1 text-lg font-semibold">
        {monthTitle(month)}
        {hijri && <span className="block text-sm font-normal text-muted-foreground">{hijri}</span>}
      </h2>
      <Button onClick={() => onMove(null)}>{m.cal_today()}</Button>
      <Button
        size="icon"
        variant="ghost"
        aria-label={m.calendar_previous_month()}
        onClick={() => onMove(moveMonth(month, -1))}
      >
        <CaretLeftIcon />
      </Button>
      <Button
        size="icon"
        variant="ghost"
        aria-label={m.calendar_next_month()}
        onClick={() => onMove(moveMonth(month, 1))}
      >
        <CaretRightIcon />
      </Button>
    </div>
  );
}
