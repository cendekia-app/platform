import type { ChildAttendance, ChildDay } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { PaperPlaneRightIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { daySpan } from "~/lib/week";

import { childLeaveQuery } from "../hooks/child-api";
import { letterDays } from "../model/attendance-book";
import { AttendanceLeaves } from "./attendance-leaves";
import { LeaveSheet } from "./leave-sheet";

type Range = { from: string; through: string };

const dates = (ranges: Range[]) =>
  ranges.map(({ from, through }) => daySpan(from, through)).join(", ");

/** A letter and a correction are different events. Keep the teacher's marks in view for both. */
export function GuardianDays({
  days,
  child,
  name,
  attendance,
}: {
  child: string;
  name: string;
  attendance: ChildAttendance;
  days: ChildDay[];
}) {
  const { data, isError } = useQuery(childLeaveQuery(child));
  const leave = !isError && data && "items" in data ? data : undefined;
  const [open, setOpen] = useState(false);
  const { pending, sent } = letterDays(attendance, leave?.items ?? []);
  const [first] = pending;
  const onlyPending = isOnlyMark(days, pending);
  return (
    <>
      {!onlyPending && <AttendanceLeaves days={days} />}
      {first && (
        <AbsenceAlert
          name={name}
          pending={pending}
          only={onlyPending}
          send={leave ? () => setOpen(true) : undefined}
        />
      )}
      {sent.length > 0 && (
        <output className="flex flex-wrap items-baseline justify-between gap-2 text-sm">
          <Badge tone="success">{m.leave_sent()}</Badge>
          {days.length > 1 && <span className="text-muted-foreground">{dates(sent)}</span>}
        </output>
      )}
      {first && open && leave && (
        <LeaveSheet child={child} reach={leave} days={first} onClose={() => setOpen(false)} />
      )}
    </>
  );
}

// With only one unexplained mark, the dated sentence is the entry itself.
function isOnlyMark(days: ChildDay[], pending: Range[]) {
  const [mark] = days;
  const [range] = pending;
  return (
    days.length === 1 &&
    pending.length === 1 &&
    mark?.status === "alpa" &&
    range?.from === mark.day &&
    range.through === mark.day
  );
}

function AbsenceAlert({
  name,
  pending,
  only,
  send,
}: {
  name: string;
  pending: Range[];
  only: boolean;
  send: (() => void) | undefined;
}) {
  const message = (
    <p className="min-w-0 flex-1 text-sm wrap-anywhere">
      <strong className="font-medium text-destructive-ink">{m.absent_title({ name })}</strong>{" "}
      {m.absent_days({ days: dates(pending) })}
    </p>
  );
  return (
    <div role="alert" className="flex flex-col gap-3 sm:flex-row sm:items-center">
      {only ? (
        <ol className="flex-1">
          <li>{message}</li>
        </ol>
      ) : (
        message
      )}
      {send && (
        <Button variant="primary" onClick={send}>
          <PaperPlaneRightIcon aria-hidden />
          {m.leave_send()}
        </Button>
      )}
    </div>
  );
}
