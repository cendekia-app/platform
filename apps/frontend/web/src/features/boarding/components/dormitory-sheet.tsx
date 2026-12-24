import type { Dormitory } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { NumberStepper } from "@cendekia/ui/components/number-stepper";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog } from "~/components/forms/ask-dialog";
import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { boardingApi, keys } from "../hooks/boarding-api";
import { draftsOf, formOf, newRoom, type RoomDraft } from "../model/beds";

/** The server's own limits. */
const mostRooms = 200;
const mostBeds = 100;

/** Adds a dormitory or changes one: who it is for, its caretaker and its rooms (0063 FR-001). */
export function DormitorySheet({
  unit,
  dormitory,
  onSaved,
  onClose,
}: {
  unit: string;
  dormitory?: Dormitory;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [gender, setGender] = useState<Dormitory["gender"]>(dormitory?.gender ?? "male");
  const [rooms, setRooms] = useState(() => (dormitory ? draftsOf(dormitory.rooms) : [newRoom(0)]));
  const [closing, close] = useState(false);
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => boardingApi.staff(unit) });
  const inhabited = rooms.some(({ held }) => held > 0);
  return (
    <FormSheet
      title={dormitory ? m.dorm_change() : m.dorm_new()}
      submit={dormitory ? m.dorm_change() : m.dorm_new()}
      send={(_, form) =>
        boardingApi.save(
          unit,
          {
            name: formText(form, "name"),
            staffId: formText(form, "staffId"),
            gender,
            rooms: formOf(rooms),
          },
          dormitory,
        )
      }
      onSaved={() => onSaved(m.dorm_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.dorm_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={100}
              pattern=".*\S.*"
              title={m.form_required()}
              placeholder={m.dorm_name_example()}
              defaultValue={dormitory?.name}
            />
          </Field>
          <Field label={m.dorm_for()}>
            <ChoiceGroup
              className="grid grid-cols-2"
              value={gender}
              disabled={inhabited}
              onValueChange={(next) => {
                setGender(next === "female" ? "female" : "male");
                changed();
              }}
            >
              <ChoiceItem value="male">{m.dorm_male()}</ChoiceItem>
              <ChoiceItem value="female">{m.dorm_female()}</ChoiceItem>
            </ChoiceGroup>
          </Field>
          <ListState query={staff} explain={errorMessage}>
            {(rows) => (
              <Field label={m.dorm_caretaker()} error={errors.staffId}>
                <SearchSelect
                  name="staffId"
                  required
                  placeholder={m.dorm_caretaker_pick()}
                  defaultValue={dormitory?.staffId}
                  onValueChange={changed}
                  options={rows.map(({ id, fullName }) => ({ value: id, label: fullName }))}
                />
              </Field>
            )}
          </ListState>
          <RoomFields
            rooms={rooms}
            onChange={(next) => {
              setRooms(next);
              changed();
            }}
          />
          {dormitory && !inhabited && (
            <Button
              variant="ghost"
              className="self-start pointer-coarse:min-h-11"
              onClick={() => close(true)}
            >
              {m.dorm_archive()}
            </Button>
          )}
          {dormitory && closing && (
            <AskDialog
              title={m.dorm_archive_ask()}
              about={m.dorm_archive_about()}
              action={m.dorm_archive()}
              send={() => boardingApi.close(unit, dormitory)}
              onDone={() => onSaved(m.dorm_archived())}
              onClose={() => close(false)}
            />
          )}
        </>
      )}
    </FormSheet>
  );
}

/** The rooms in the order they are shown. One that holds residents keeps enough beds and cannot be removed. */
function RoomFields({
  rooms,
  onChange,
}: {
  rooms: readonly RoomDraft[];
  onChange: (rooms: RoomDraft[]) => void;
}) {
  const set = (key: string, change: Partial<RoomDraft>) =>
    onChange(rooms.map((room) => (room.key === key ? { ...room, ...change } : room)));
  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1.5 text-sm font-medium">{m.dorm_rooms()}</legend>
      <div className="flex items-center gap-2 text-xs text-muted-foreground" aria-hidden>
        <span className="min-w-0 flex-1">{m.dorm_name_column()}</span>
        <span className="w-28">{m.dorm_beds()}</span>
        <span className="w-9 pointer-coarse:w-11" />
      </div>
      {rooms.map(({ key, name, beds, held }, index) => {
        const number = String(index + 1);
        return (
          <div key={key} className="flex items-center gap-2">
            <Input
              aria-label={m.dorm_room_name({ number })}
              required
              maxLength={60}
              pattern=".*\S.*"
              title={m.form_required()}
              className="min-w-0 flex-1"
              value={name}
              onChange={(event) => set(key, { name: event.target.value })}
            />
            <NumberStepper
              className="w-28 shrink-0"
              label={m.dorm_room_beds({ number })}
              value={beds}
              min={Math.max(1, held)}
              max={mostBeds}
              onValueChange={(next) => set(key, { beds: next })}
            />
            <Button
              variant="ghost"
              size="icon"
              className="shrink-0 pointer-coarse:size-11"
              aria-label={m.dorm_room_remove({ number })}
              disabled={held > 0 || rooms.length === 1}
              onClick={() => onChange(rooms.filter((room) => room.key !== key))}
            >
              <TrashIcon aria-hidden />
            </Button>
          </div>
        );
      })}
      {rooms.length < mostRooms && (
        <Button
          className="self-start pointer-coarse:min-h-11"
          onClick={() => onChange([...rooms, newRoom(rooms.length)])}
        >
          <PlusIcon aria-hidden />
          {m.dorm_room_add()}
        </Button>
      )}
    </fieldset>
  );
}
