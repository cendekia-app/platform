import type { ResidentLeave } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { type Fact, Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { Check } from "~/components/forms/check";
import { Failure } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { useCommand } from "~/components/forms/use-command";
import { companyLine, leaveKinds, standingOf } from "~/lib/boarding-leave";
import { longDay, momentText, shortPlainDay } from "~/lib/day-text";

import { boardingApi, keys } from "../hooks/boarding-api";
import { mayGo } from "../model/leaves";
import type { LeaveAccess } from "./leaves-page";

type Props = {
  unit: string;
  leave: ResidentLeave;
  today: string;
  can: LeaveAccess;
  onSaved: (text: string) => void;
  onClose: () => void;
};

/** One leave: who may take the pupil along, and the step that comes next (0063 UX-002). */
export function LeaveSheet(props: Props) {
  const { unit, leave, can, onSaved, onClose } = props;
  const [asked, ask] = useState<"refuse" | "cancel">();
  if (asked === "refuse")
    return (
      <ReasonDialog
        title={m.lvo_refuse_title()}
        about={m.lvo_refuse_about()}
        action={m.lvo_refuse_title()}
        example={m.lvo_refuse_example()}
        send={(note) => boardingApi.decide(unit, leave.id, false, note)}
        onDone={() => onSaved(m.lvo_refused())}
        onClose={() => ask(undefined)}
      />
    );
  const standing = standingOf(leave);
  const unused = leave.state === "asked" || leave.state === "approved";
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{leave.studentName}</SheetTitle>
          <SheetDescription>{companyLine(leave)}</SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          <Badge tone={standing.tone} className="self-start">
            {standing.name}
          </Badge>
          <NextStep {...props} onRefuse={() => ask("refuse")} />
          <LeaveFacts unit={unit} leave={leave} />
          {unused && can.cancel && (
            <Button
              variant="ghost"
              className="self-start pointer-coarse:min-h-11"
              onClick={() => ask("cancel")}
            >
              {m.brd_cancel()}
            </Button>
          )}
          {asked === "cancel" && (
            <AskDialog
              title={m.brd_cancel_ask()}
              about={m.brd_cancel_about()}
              action={m.brd_cancel()}
              send={() => boardingApi.cancel(unit, leave.id)}
              onDone={() => onSaved(m.brd_cancelled())}
              onClose={() => ask(undefined)}
            />
          )}
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function NextStep({
  unit,
  leave,
  today,
  can,
  onSaved,
  onRefuse,
}: Props & { onRefuse: () => void }) {
  const [checked, check] = useState(false);
  const { id, state, studentName: name } = leave;
  const step = useCommand<{ send: () => Promise<unknown>; text: string }, string>({
    send: async (_, { send, text }) => {
      await send();
      return text;
    },
    done: onSaved,
  });
  const run = (send: () => Promise<unknown>, text: string) => () => step.run({ send, text });
  const press = {
    variant: "primary",
    loading: step.busy,
    className: "pointer-coarse:min-h-11",
  } as const;
  if (state === "asked" && can.decide)
    return (
      <Step failure={step.failure}>
        <Button
          {...press}
          onClick={run(() => boardingApi.decide(unit, id, true), m.lvo_approved_done())}
        >
          {m.lvo_approve()}
        </Button>
        <Button className="pointer-coarse:min-h-11" disabled={step.busy} onClick={onRefuse}>
          {m.lvo_refuse()}
        </Button>
      </Step>
    );
  if (state === "outside" && can.pass)
    return (
      <Step failure={step.failure}>
        <Button
          {...press}
          onClick={run(() => boardingApi.back(unit, id), m.lvo_return_done({ name }))}
        >
          {m.lvo_return()}
        </Button>
      </Step>
    );
  if (state !== "approved" || !can.pass) return null;
  if (!mayGo(leave, today))
    return (
      <p className="text-sm text-muted-foreground">
        {m.lvo_not_yet({ day: longDay(leave.begins) })}
      </p>
    );
  const named = leave.company === "named";
  return (
    <>
      {named && (
        <Check
          label={m.lvo_identity({ name: leave.companionName })}
          checked={checked}
          onChange={check}
        />
      )}
      <Step failure={step.failure}>
        <Button
          {...press}
          disabled={named && !checked}
          onClick={run(() => boardingApi.go(unit, id, checked), m.lvo_go_done({ name }))}
        >
          {m.lvo_go()}
        </Button>
      </Step>
    </>
  );
}

const Step = ({ failure, children }: { failure?: string; children: React.ReactNode }) => (
  <div>
    <div className="flex flex-wrap gap-2">{children}</div>
    <Failure text={failure} />
  </div>
);

const via = { portal: m.lvo_portal, in_person: m.lvo_in_person, phone: m.lvo_phone };

function LeaveFacts({ unit, leave }: { unit: string; leave: ResidentLeave }) {
  const { guardianId } = leave;
  const options = useQuery({
    queryKey: keys.options(unit, leave.studentId),
    queryFn: () => boardingApi.options(unit, leave.studentId),
    enabled: !!guardianId,
    gcTime: 0,
  });
  const agreed = options.data?.guardians.find(({ id }) => id === guardianId)?.name;
  const items: (Fact | false | undefined)[] = [
    { label: m.brd_kind(), value: leaveKinds[leave.kind]() },
    { label: m.brd_begins(), value: shortPlainDay(leave.begins) },
    { label: m.brd_due(), value: momentText(leave.dueAt) },
    !!leave.wentAt && { label: m.brd_went(), value: momentText(leave.wentAt) },
    !!leave.returnedAt && { label: m.brd_back(), value: momentText(leave.returnedAt) },
    { label: m.brd_reason(), value: leave.reason },
    !!guardianId && { label: m.lvo_agreed(), value: agreed ?? "–" },
    !!leave.via && { label: m.lvo_via(), value: via[leave.via]() },
    !!leave.note && { label: m.brd_note(), value: leave.note },
  ];
  return <Facts items={items.filter((item): item is Fact => !!item)} />;
}
