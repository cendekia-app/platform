import type { ChildAttendance as Attendance, ChildDay } from "@cendekia/api-client/attendance";
import { formatDate, formatMonthYear } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { CalendarCheckIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { daySpan } from "~/lib/week";

import { childAttendanceQuery } from "../hooks/child-api";
import { openPage, recentDays } from "../model/attendance-book";
import { GuardianDays } from "./absence-alert";
import { DayStatus } from "./attendance-leaves";
import { PartContent, PartNote } from "./part-card";

const icon = <CalendarCheckIcon />;

export function ChildAttendance({ child, name }: { child: string; name?: string }) {
  const query = useQuery(childAttendanceQuery(child));
  const days =
    name !== undefined && !query.isError && query.data && "days" in query.data
      ? openPage(query.data.days)
      : [];

  return (
    <Card aria-label={m.nav_attendance()}>
      <CardHeader title={m.nav_attendance()} icon={icon} description={period(days)} />
      <CardBody>
        <PartContent query={query}>
          {(attendance) => {
            const arrived = <Arrival arrival={attendance.arrival} />;
            if (!attendance.days.length)
              return (
                <>
                  {arrived}
                  <PartNote>{m.child_attendance_none()}</PartNote>
                </>
              );
            if (name !== undefined)
              return (
                <div className="@container flex flex-col gap-3">
                  {arrived}
                  <GuardianDays child={child} name={name} attendance={attendance} days={days} />
                  <div className="border-t pt-3">
                    <Totals attendance={attendance} compact />
                    {attendance.days.length > recentDays && (
                      <Days days={attendance.days.slice(recentDays)} older />
                    )}
                  </div>
                </div>
              );
            return (
              <>
                {arrived}
                <Totals attendance={attendance} />
                <Days days={attendance.days} />
              </>
            );
          }}
        </PartContent>
      </CardBody>
    </Card>
  );
}

function period(days: ChildDay[]) {
  const from = days[0]?.day;
  const to = days.at(-1)?.day;
  if (!from || !to || from === to) return undefined;
  return from.slice(0, 7) === to.slice(0, 7) ? formatMonthYear(new Date(from)) : daySpan(from, to);
}

function Totals({
  attendance: { hadir, sakit, izin, alpa, late },
  compact = false,
}: {
  attendance: Attendance;
  compact?: boolean;
}) {
  const totals = [
    [m.presence_hadir(), hadir],
    [m.presence_sakit(), sakit],
    [m.presence_izin(), izin],
    [m.presence_alpa(), alpa],
  ] as const;
  return (
    <>
      <p className="text-sm text-muted-foreground">{m.child_attendance_semester()}</p>
      <dl
        className={
          compact
            ? "mt-1 flex flex-wrap justify-between gap-x-3 gap-y-1 text-sm"
            : "mt-1 grid grid-cols-4 gap-2"
        }
      >
        {totals.map(([label, days]) => (
          <div
            key={label}
            className={compact ? "flex items-baseline gap-1" : "flex flex-col-reverse"}
          >
            <dt className="text-sm text-muted-foreground">{label}</dt>
            <dd className={compact ? "font-semibold tabular" : "text-2xl font-semibold tabular"}>
              {days}
            </dd>
          </div>
        ))}
      </dl>
      {late > 0 && (
        <p className="mt-2 text-sm text-muted-foreground">{m.child_late({ count: late })}</p>
      )}
    </>
  );
}

function Days({ days, older = false }: { days: ChildDay[]; older?: boolean }) {
  const [all, showAll] = useState(false);
  return (
    <>
      {(all || !older) && (
        <ul className="mt-3 divide-y divide-border border-t border-border">
          {(all ? days : days.slice(0, recentDays)).map((day) => {
            return (
              <li key={day.day} className="flex min-h-11 items-center justify-between gap-3 py-2">
                <span className="min-w-0">{formatDate(new Date(day.day), { weekday: true })}</span>
                <DayStatus mark={day} />
              </li>
            );
          })}
        </ul>
      )}
      {!all && (older || days.length > recentDays) && (
        <Button className="mt-3 min-h-11 self-start" onClick={() => showAll(true)}>
          {m.deposit_more()}
        </Button>
      )}
    </>
  );
}

/** The last time the child checked in at the school gate. */
function Arrival({ arrival }: Pick<Attendance, "arrival">) {
  if (!arrival) return null;
  return (
    <p className="mb-3 rounded-md bg-subtle p-3 text-base tabular-nums">
      {m.gate_family_time({
        day: formatDate(new Date(arrival.day)),
        time: arrival.localTime,
      })}
    </p>
  );
}
