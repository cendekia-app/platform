import type { ChildAttendance as Attendance, ChildDay } from "@cendekia/api-client/attendance";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { CalendarCheckIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { childAttendanceQuery } from "../hooks/child-api";
import { dayMark } from "../model/wording";
import { PartCard, PartNote } from "./part-card";

const recentDays = 5;
const calendar = <CalendarCheckIcon />;

export function ChildAttendance({ child }: { child: string }) {
  const query = useQuery(childAttendanceQuery(child));
  return (
    <PartCard title={m.nav_attendance()} icon={calendar} query={query}>
      {(attendance) => (
        <>
          {attendance.arrival && (
            <p className="mb-3 rounded-md bg-subtle p-3 text-base tabular-nums">
              {m.gate_family_time({
                day: formatDate(new Date(attendance.arrival.day)),
                time: attendance.arrival.localTime,
              })}
            </p>
          )}
          {attendance.days.length === 0 ? (
            <PartNote>{m.child_attendance_none()}</PartNote>
          ) : (
            <>
              <Totals attendance={attendance} />
              <Days days={attendance.days} />
            </>
          )}
        </>
      )}
    </PartCard>
  );
}

function Totals({ attendance: { hadir, sakit, izin, alpa, late } }: { attendance: Attendance }) {
  const totals = [
    [m.presence_hadir(), hadir],
    [m.presence_sakit(), sakit],
    [m.presence_izin(), izin],
    [m.presence_alpa(), alpa],
  ] as const;
  return (
    <>
      <p className="text-sm text-muted-foreground">{m.child_attendance_semester()}</p>
      <dl className="mt-1 grid grid-cols-4 gap-2">
        {totals.map(([label, days]) => (
          <div key={label} className="flex flex-col-reverse">
            <dt className="text-sm text-muted-foreground">{label}</dt>
            <dd className="text-2xl font-semibold tabular">{days}</dd>
          </div>
        ))}
      </dl>
      {late > 0 && (
        <p className="mt-2 text-sm text-muted-foreground">{m.child_late({ count: late })}</p>
      )}
    </>
  );
}

function Days({ days }: { days: ChildDay[] }) {
  const [all, showAll] = useState(false);
  return (
    <>
      <ul className="mt-3 divide-y divide-border border-t border-border">
        {(all ? days : days.slice(0, recentDays)).map((day) => {
          const { label, tone } = dayMark(day);
          return (
            <li key={day.day} className="flex min-h-11 items-center justify-between gap-3 py-2">
              <span className="min-w-0">{formatDate(new Date(day.day), { weekday: true })}</span>
              <Badge tone={tone}>{label}</Badge>
            </li>
          );
        })}
      </ul>
      {!all && days.length > recentDays && (
        <Button className="mt-3 min-h-11 self-start" onClick={() => showAll(true)}>
          {m.deposit_more()}
        </Button>
      )}
    </>
  );
}
