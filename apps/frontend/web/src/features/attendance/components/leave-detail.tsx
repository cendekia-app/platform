import type { ClassLeaveNotice } from "@cendekia/api-client/attendance";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { ArrowRightIcon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";

import { daySpan } from "~/lib/week";

import { choiceLabel } from "../model/marks";
import { shortDay } from "../model/school-day";

/** One notice in full, with the way to every register that still disagrees with it. */
export function LeaveDetail({
  unit,
  notice,
  onClose,
}: {
  unit: string;
  notice: ClassLeaveNotice;
  onClose: () => void;
}) {
  const kind = choiceLabel[notice.kind]();
  const days = daySpan(notice.firstDay, notice.lastDay);
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">
            {m.inbox_pupil_class({ name: notice.studentName, group: notice.classGroupName })}
          </SheetTitle>
          <SheetDescription>{m.leave_line({ kind, days })}</SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-3">
          <p className="wrap-anywhere whitespace-pre-line">{notice.reason}</p>
          <p className="text-sm text-muted-foreground">
            {m.abs_sent({ time: formatDateTime(new Date(notice.sentAt)) })}
          </p>
          {notice.daysToCheck.length > 0 && (
            <div className="flex w-full flex-col gap-3">
              <p className="text-sm text-muted-foreground">{m.abs_check_hint()}</p>
              {notice.daysToCheck.map((day) => (
                <Button
                  key={day}
                  variant={notice.daysToCheck.length === 1 ? "primary" : "secondary"}
                  asChild
                  className="min-h-11"
                >
                  <Link
                    to="/attendance/students"
                    search={{ unit, tanggal: day, kelas: notice.classGroupId }}
                  >
                    {m.abs_open_day({ day: shortDay(day) })}
                    <ArrowRightIcon aria-hidden />
                  </Link>
                </Button>
              ))}
            </div>
          )}
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}
