import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Notice } from "@cendekia/ui/components/notice";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { dateRanges } from "~/lib/day-ranges";
import { daySpan } from "~/lib/week";

import { childAttendanceQuery, childLeaveQuery } from "../hooks/child-api";
import { LeaveSheet } from "./leave-sheet";

/** Days the school recorded without a reason, until the guardian gives one or the teacher corrects them (0037 UX-005). */
export function AbsenceAlert({ child, name }: { child: string; name: string }) {
  const attendance = useQuery(childAttendanceQuery(child)).data;
  const leave = useQuery(childLeaveQuery(child)).data;
  const [open, setOpen] = useState(false);
  const ranges = dateRanges(
    attendance && "unexplained" in attendance ? attendance.unexplained : [],
  );
  const [first] = ranges;
  if (!first) return null;
  const takesNotices = !!leave && "items" in leave;
  return (
    <>
      <Notice
        tone="warning"
        title={m.absent_title({ name })}
        action={
          takesNotices && (
            <Button className="min-h-11" onClick={() => setOpen(true)}>
              {m.leave_send()}
            </Button>
          )
        }
      >
        {m.absent_days({
          days: ranges.map(({ from, through }) => daySpan(from, through)).join(", "),
        })}
      </Notice>
      {takesNotices && open && (
        <LeaveSheet child={child} reach={leave} days={first} onClose={() => setOpen(false)} />
      )}
    </>
  );
}
