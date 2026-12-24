import type { Subject } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { PlusIcon } from "@phosphor-icons/react";

import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { learningApi } from "../hooks/learning-api";
import type { Meeting } from "../model/week";
import { PlanList } from "./plan-list";

/** Picks the plan a lesson follows, starts a new one, or takes the plan off the lesson. */
export function ChoosePlan({
  unit,
  meeting: { teachingId, day, subjectId, subjectName, className, plan },
  subjects,
  onWrite,
  onDone,
  onClose,
}: {
  unit: string;
  meeting: Meeting;
  subjects: readonly Subject[];
  onWrite: () => void;
  onDone: () => void;
  onClose: () => void;
}) {
  const set = useCommand<string | undefined, unknown>({
    send: (key, planId) => learningApi.setPlan(unit, key, [{ teachingId, day }], planId),
    done: onDone,
  });
  return (
    <Sheet open onOpenChange={(open) => !open && !set.busy && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.lrn_choose({ subject: subjectName, name: className })}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <PlanList
            unit={unit}
            subjectId={subjectId}
            subjects={subjects}
            writes
            onOpen={({ id }) => set.run(id)}
          />
          <Failure text={set.failure} />
        </SheetBody>
        <SheetFooter>
          {plan && (
            <Button variant="ghost" loading={set.busy} onClick={() => set.run(undefined)}>
              {m.lrn_take_off()}
            </Button>
          )}
          <Button className="sm:ml-auto" variant="primary" disabled={set.busy} onClick={onWrite}>
            <PlusIcon aria-hidden />
            {m.lrn_plan_add()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
