import type { Observation, ObservedPupil } from "@cendekia/api-client/preschool";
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
import { useState } from "react";

import type { Semester } from "~/api/semesters";
import { AskDialog } from "~/components/forms/ask-dialog";

import { preschoolApi } from "../hooks/preschool-api";
import { ObservationList } from "./observation-list";
import { ObservationSheet } from "./observation-sheet";

/** Everything seen of one child in a semester; the writer can still correct their own words. */
export function ObservedPupilSheet({
  unit,
  pupil,
  semester,
  today,
  onChanged,
  onClose,
}: {
  unit: string;
  pupil: ObservedPupil;
  semester: Semester;
  today: string;
  onChanged: (text: string) => void;
  onClose: () => void;
}) {
  const [changing, change] = useState<Observation>();
  const [discarding, discard] = useState<Observation>();
  if (changing)
    return (
      <ObservationSheet
        unit={unit}
        pupils={[pupil]}
        today={today}
        written={changing}
        onSaved={() => {
          change(undefined);
          onChanged(m.obs_saved());
        }}
        onClose={() => change(undefined)}
      />
    );
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{pupil.studentName}</SheetTitle>
          <SheetDescription>{semester.name}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ObservationList
            unit={unit}
            child={pupil.studentId}
            semester={semester.id}
            actions={(observation) =>
              observation.mine && (
                <div className="flex flex-wrap gap-2">
                  <Button className="pointer-coarse:min-h-11" onClick={() => change(observation)}>
                    {m.obs_change()}
                  </Button>
                  <Button
                    variant="ghost"
                    className="pointer-coarse:min-h-11"
                    onClick={() => discard(observation)}
                  >
                    {m.obs_discard()}
                  </Button>
                </div>
              )
            }
          />
          {discarding && (
            <AskDialog
              title={m.obs_discard_ask()}
              about={m.obs_discard_about()}
              action={m.obs_discard()}
              send={() => preschoolApi.discard(unit, discarding)}
              onDone={() => {
                discard(undefined);
                onChanged(m.obs_discarded());
              }}
              onClose={() => discard(undefined)}
            />
          )}
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}
