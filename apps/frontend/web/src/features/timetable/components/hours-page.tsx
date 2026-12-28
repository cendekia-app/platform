import type { LessonHours, SchoolDay } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ClockIcon, PlusIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { YearState } from "~/components/states/year-state";
import { useSchoolYear } from "~/hooks/use-school-year";
import { dayName, weekdays } from "~/lib/week";

import { keys, useTimetable } from "../hooks/timetable-api";
import { dayGroups, daysName, planOf, shown, usualDay } from "../model/hours";
import { lessonsIn } from "../model/schedule";
import { HoursSheet, type HoursDraft } from "./hours-sheet";
import { YearSelect } from "./year-frame";

/** When lessons and breaks start and end, per day of the week (spec 0035 FR-001). */
export function HoursPage({ unit, canSave }: { unit: string | null; canSave: boolean }) {
  return unit ? <Hours unit={unit} canSave={canSave} /> : <PickUnit title={m.nav_lesson_hours()} />;
}

function Hours({ unit, canSave }: { unit: string; canSave: boolean }) {
  const client = useQueryClient();
  const [asked, ask] = useQueryState("tahun", parseAsString);
  const [draft, edit] = useState<HoursDraft>();
  const years = useSchoolYear(unit, asked);
  const { items, year } = years;
  const query = useTimetable(unit, year?.id);
  const week = query.data?.hours;
  const free = weekdays.filter((day) => !week?.days.some(({ weekday }) => weekday === day));
  const add = () => {
    const last = week && dayGroups(week)[0];
    edit({
      days: week?.days.length ? [] : [1, 2, 3, 4],
      plan: last ? planOf(last.day) : usualDay(),
    });
  };
  const refresh = () => void client.invalidateQueries({ queryKey: keys.timetable(unit, year?.id) });
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_lesson_hours()}
        actions={
          year && (
            <>
              <YearSelect items={items} value={year.id} onChange={(id) => void ask(id)} />
              {canSave && !!week?.days.length && free.length > 0 && (
                <Button variant="primary" onClick={add}>
                  <PlusIcon />
                  {m.tt_add_days()}
                </Button>
              )}
            </>
          )
        }
      />
      <YearState years={years}>
        {() => (
          <Block>
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                week?.days.length === 0 ? (
                  <Card>
                    <EmptyState
                      icon={<ClockIcon />}
                      title={m.tt_no_hours()}
                      description={m.tt_no_hours_hint()}
                      action={
                        canSave && (
                          <Button variant="primary" onClick={add}>
                            {m.tt_set_hours()}
                          </Button>
                        )
                      }
                    />
                  </Card>
                ) : undefined
              }
            >
              {({ hours }) => (
                <div className="grid items-start gap-4 @3xl:grid-cols-2 @6xl:grid-cols-3">
                  {dayGroups(hours).map(({ weekdays: days, day }) => (
                    <DayCard
                      key={days.join()}
                      days={days}
                      day={day}
                      {...(canSave ? { onEdit: () => edit({ days, plan: planOf(day) }) } : {})}
                    />
                  ))}
                </div>
              )}
            </ListState>
          </Block>
        )}
      </YearState>
      {draft && year && week && (
        <HoursSheet
          unit={unit}
          year={year.id}
          week={week}
          draft={draft}
          onSaved={(saved: LessonHours) => {
            edit(undefined);
            toast.success(m.tt_hours_saved({ count: formatNumber(saved.days.length) }));
            refresh();
          }}
          onClose={() => {
            edit(undefined);
            refresh();
          }}
        />
      )}
    </Page>
  );
}

function DayCard({
  days,
  day,
  onEdit,
}: {
  days: readonly number[];
  day: SchoolDay;
  onEdit?: () => void;
}) {
  const last = day.hours.at(-1);
  return (
    <Card>
      <CardHeader
        icon={false}
        title={daysName(days)}
        description={m.tt_day_facts({
          count: formatNumber(lessonsIn(day.hours).length),
          from: shown(day.hours[0]?.startsAt ?? ""),
          to: shown(last?.endsAt ?? ""),
        })}
        actions={
          onEdit && (
            <Button
              size="sm"
              aria-label={m.tt_edit_day({ days: days.map(dayName).join(", ") })}
              onClick={onEdit}
            >
              {m.tt_edit()}
            </Button>
          )
        }
      />
      <ol className="flex flex-col px-5 pt-2 pb-4 text-sm">
        {day.hours.map((hour) => (
          <li
            key={hour.startsAt}
            className="flex min-h-10 items-center gap-4 border-b py-2 last:border-b-0"
          >
            <span className="w-24 shrink-0 text-muted-foreground tabular">
              {shown(hour.startsAt)}–{shown(hour.endsAt)}
            </span>
            {hour.number === undefined ? (
              <span className="min-w-0 text-muted-foreground">{hour.label}</span>
            ) : (
              <span className="min-w-0 font-medium">
                {m.tt_hour({ number: formatNumber(hour.number) })}
              </span>
            )}
          </li>
        ))}
      </ol>
    </Card>
  );
}
