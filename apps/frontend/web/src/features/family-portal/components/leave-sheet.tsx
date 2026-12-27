import type { ChildLeaveNotices, NewLeaveNotice } from "@cendekia/api-client/attendance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQueryClient } from "@tanstack/react-query";
import { type SyntheticEvent, useId, useState } from "react";
import { toast } from "sonner";

import { useCommand } from "~/components/forms/use-command";
import { addDays } from "~/lib/week";

import { leaveChanged, sendLeave } from "../hooks/child-api";
import { leaveKind } from "../model/wording";

/** The server's own limits (0037 BR-005, BR-007). */
const longestReason = 500;
const longestLeave = 31;

/** Tells the school that the child is sick or away. */
export function LeaveSheet({
  child,
  reach,
  days,
  onClose,
}: {
  child: string;
  reach: Pick<ChildLeaveNotices, "today" | "earliestDay" | "latestDay">;
  /** The days the form opens with. */
  days: { from: string; through: string };
  onClose: () => void;
}) {
  const client = useQueryClient();
  const form = useId();
  const [notice, setNotice] = useState<NewLeaveNotice>({
    kind: "sakit",
    firstDay: days.from,
    lastDay: days.through,
    reason: "",
  });
  const command = useCommand({
    send: (key, input: NewLeaveNotice) => sendLeave(child, key, input),
    done: () => {
      toast.success(m.leave_sent());
      void leaveChanged(client, child);
      onClose();
    },
  });
  const change = (part: Partial<NewLeaveNotice>) => {
    command.changed();
    setNotice((now) => ({ ...now, ...part }));
  };
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    if (notice.reason.trim()) command.run(notice);
  };
  const { firstDay, lastDay } = notice;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.leave_send()}</SheetTitle>
          <SheetDescription>{m.leave_send_hint()}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <form id={form} onSubmit={submit} className="flex flex-col gap-5">
            <Field label={m.leave_kind()}>
              <ChoiceGroup
                className="grid grid-cols-2"
                value={notice.kind}
                onValueChange={(kind) => change({ kind: kind as NewLeaveNotice["kind"] })}
              >
                <ChoiceItem value="sakit">{leaveKind.sakit()}</ChoiceItem>
                <ChoiceItem value="izin">{leaveKind.izin()}</ChoiceItem>
              </ChoiceGroup>
            </Field>
            <div className="grid gap-5 sm:grid-cols-2">
              <Field label={m.leave_first()}>
                <DatePicker
                  value={firstDay}
                  today={reach.today}
                  min={reach.earliestDay}
                  max={reach.latestDay}
                  onChange={(day) =>
                    change({ firstDay: day, lastDay: day > lastDay ? day : lastDay })
                  }
                />
              </Field>
              <Field label={m.leave_last()}>
                <DatePicker
                  value={lastDay}
                  today={reach.today}
                  min={firstDay}
                  max={addDays(firstDay, longestLeave - 1)}
                  onChange={(day) => change({ lastDay: day })}
                />
              </Field>
            </div>
            <Field label={m.leave_reason()} hint={m.leave_reason_hint()} error={command.failure}>
              <Textarea
                value={notice.reason}
                maxLength={longestReason}
                readOnly={command.busy}
                onChange={(event) => change({ reason: event.target.value })}
              />
            </Field>
          </form>
        </SheetBody>
        <SheetFooter>
          <Button
            type="submit"
            form={form}
            variant="primary"
            className="pointer-coarse:min-h-11"
            loading={command.busy}
            disabled={!notice.reason.trim()}
          >
            {m.leave_send()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
