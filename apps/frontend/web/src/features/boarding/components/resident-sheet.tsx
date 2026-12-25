import type { Dormitory } from "@cendekia/api-client/boarding";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormSheet } from "~/components/forms/form-sheet";
import { momentText } from "~/lib/boarding-leave";
import { shortPlainDay } from "~/lib/day-text";

import { boardingApi } from "../hooks/boarding-api";
import { type FreeRoom, roomsFor, type Sleeper } from "../model/beds";

type Props = {
  unit: string;
  resident: Sleeper;
  dormitories: readonly Dormitory[];
  onSaved: (text: string) => void;
  onClose: () => void;
};

/** One resident: where they are now, and for who takes care of them, another room or none. */
export function ResidentSheet({ canMove, ...props }: Props & { canMove: boolean }) {
  const [asked, ask] = useState<"move" | "out">();
  const { unit, resident, onSaved, onClose } = props;
  const { studentId, studentName, dormitory, room } = resident;
  if (asked === "move") return <MoveSheet {...props} />;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{studentName}</SheetTitle>
          <SheetDescription>
            {m.dorm_add_to({ dormitory: dormitory.name, room: room.name })}
          </SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          <Now resident={resident} />
          {canMove && (
            <div className="flex flex-wrap gap-2">
              <Button className="pointer-coarse:min-h-11" onClick={() => ask("move")}>
                {m.dorm_move()}
              </Button>
              <Button
                variant="ghost"
                className="pointer-coarse:min-h-11"
                onClick={() => ask("out")}
              >
                {m.dorm_out()}
              </Button>
            </div>
          )}
          {asked === "out" && (
            <AskDialog
              title={m.dorm_out_ask({ name: studentName })}
              about={m.dorm_out_about({ name: studentName })}
              action={m.dorm_out()}
              send={() => boardingApi.setRoom(unit, studentId)}
              onDone={() => onSaved(m.dorm_out_done())}
              onClose={() => ask(undefined)}
            />
          )}
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function Now({ resident: { leftSchool, away, condition } }: { resident: Sleeper }) {
  const due = away && m.dorm_due({ when: momentText(away.dueAt) });
  return (
    <>
      {leftSchool && <Notice tone="warning" title={m.dorm_left()} />}
      {away && (
        <Notice
          tone={away.late ? "danger" : "info"}
          title={away.late ? m.dorm_late() : m.lvo_outside()}
        >
          {due}
        </Notice>
      )}
      {condition && (
        <Notice title={condition.outcome === "rest" ? m.hpo_rest() : m.hpo_referred()}>
          {condition.outcome === "rest" &&
            m.hpo_rest_until({ day: shortPlainDay(condition.until) })}
        </Notice>
      )}
    </>
  );
}

const placeName = ({ dormitory, room }: Pick<FreeRoom, "dormitory" | "room">) =>
  m.dorm_add_to({ dormitory: dormitory.name, room: room.name });

function MoveSheet({ unit, resident, dormitories, onSaved, onClose }: Props) {
  const places = roomsFor(dormitories, resident);
  const [picked, pick] = useState("");
  const place = places.find(({ room }) => room.id === picked);
  return (
    <FormSheet
      title={m.dorm_move()}
      description={resident.studentName}
      submit={m.dorm_move()}
      send={() => boardingApi.setRoom(unit, resident.studentId, picked)}
      onSaved={() =>
        onSaved(m.dorm_moved({ name: resident.studentName, room: place ? placeName(place) : "" }))
      }
      onClose={onClose}
    >
      {(errors, changed) => (
        <Field
          label={m.dorm_move_to()}
          hint={places.length === 0 ? m.dorm_no_room() : undefined}
          error={errors.roomId}
        >
          <SearchSelect
            name="roomId"
            required
            placeholder={m.dorm_move_pick()}
            disabled={places.length === 0}
            onValueChange={(id) => {
              pick(id);
              changed();
            }}
            options={places.map((free) => ({
              value: free.room.id,
              label: m.dorm_free({ room: placeName(free), count: formatNumber(free.free) }),
            }))}
          />
        </Field>
      )}
    </FormSheet>
  );
}
