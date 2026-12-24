import type { GatePupil, GateRecord } from "@cendekia/api-client/preschool";
import { formatTime } from "@cendekia/i18n";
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

import { type Fact, Facts } from "~/components/display/fact-list";
import { relationName } from "~/lib/collector";

import { gateState } from "../model/gate";
import type { GateAccess } from "./gate-page";
import { Handover } from "./handover";

/** One child on one day: what happened, and while they are still here, who may take them home. */
export function GatePupilSheet({
  unit,
  pupil,
  open,
  can,
  onHanded,
  onVoid,
  onClose,
}: {
  unit: string;
  pupil: GatePupil;
  /** Only today can still be recorded. */
  open: boolean;
  can: GateAccess;
  onHanded: (collector: string) => void;
  onVoid: (record: GateRecord) => void;
  onClose: () => void;
}) {
  const { arrival, pickup, voided } = pupil;
  const status = { here: m.gate_here, waiting: m.gate_waiting, gone: m.gate_gone };
  // The pickup goes first: an arrival under it cannot be the mistake that is noticed at the gate.
  const last = pickup ?? arrival;
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{pupil.studentName}</SheetTitle>
          <SheetDescription>{status[gateState(pupil)]()}</SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          {!pickup && open && can.record && (
            <Handover unit={unit} pupil={pupil} can={can} onHanded={onHanded} />
          )}
          {last && <Facts items={factsOf(arrival, pickup)} />}
          {voided.map((record) => (
            <p key={record.id} className="text-sm text-muted-foreground">
              {m.gate_voided_line({ reason: record.voidReason ?? "" })}
            </p>
          ))}
          {last && open && can.void && (
            <Button className="self-start pointer-coarse:min-h-11" onClick={() => onVoid(last)}>
              {pickup ? m.gate_void_pickup() : m.gate_void_arrival()}
            </Button>
          )}
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function factsOf(arrival: GateRecord | undefined, pickup: GateRecord | undefined): Fact[] {
  const time = (record: GateRecord) => formatTime(new Date(record.recordedAt));
  return [
    ...(arrival ? [{ label: m.gate_arrived(), value: time(arrival) }] : []),
    ...(pickup
      ? [
          { label: m.gate_gone(), value: time(pickup) },
          { label: m.gate_collector(), value: pickup.collectorName },
          { label: m.gate_relation(), value: relationName(pickup.relationship) },
          { label: m.gate_by_staff(), value: pickup.staffName ?? "–" },
        ]
      : []),
  ];
}
