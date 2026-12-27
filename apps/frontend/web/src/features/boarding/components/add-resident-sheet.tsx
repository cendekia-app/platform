import type { Enrolment } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { readClasses, readClassMembers } from "~/api/class-members";
import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { boardingApi, keys } from "../hooks/boarding-api";
import type { FreeRoom } from "../model/beds";

/** Gives a pupil a bed: first the class, then the name (0063 FR-002). */
export function AddResidentSheet({
  unit,
  place,
  today,
  taken,
  onSaved,
  onClose,
}: {
  unit: string;
  place: FreeRoom;
  today: string;
  /** Pupils who have a bed already; they move from their own sheet. */
  taken: readonly string[];
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [asked, ask] = useState<string>();
  const [pupil, pick] = useState<Enrolment>();
  const classes = useQuery({
    queryKey: keys.classes(unit),
    queryFn: () => readClasses(unit, today),
  });
  const group = asked ?? classes.data?.items[0]?.id ?? "";
  const members = useQuery({
    queryKey: keys.members(unit, group),
    queryFn: () => readClassMembers(unit, classes.data?.semesterId ?? "", group),
    enabled: group !== "",
    gcTime: 0,
  });
  return (
    <FormDialog
      title={m.dorm_add()}
      description={m.dorm_add_to({ dormitory: place.dormitory.name, room: place.room.name })}
      submit={m.dorm_add()}
      send={async (_, form) => {
        await boardingApi.setRoom(unit, formText(form, "studentId"), place.room.id);
        return pupil?.studentName ?? "";
      }}
      onSaved={(name) => onSaved(m.dorm_added({ name }))}
      onClose={onClose}
    >
      {(errors, changed) => (
        <ListState
          query={classes}
          explain={errorMessage}
          empty={
            classes.data?.items.length === 0 ? <Nobody>{m.gate_no_class_hint()}</Nobody> : undefined
          }
        >
          {({ items }) => (
            <>
              <Field label={m.dorm_class()}>
                <Select
                  value={group}
                  onValueChange={(next) => {
                    ask(next);
                    pick(undefined);
                    changed();
                  }}
                  options={items.map(({ id, name }) => ({ value: id, label: name }))}
                />
              </Field>
              <ListState query={members} explain={errorMessage}>
                {(rows) => {
                  const free = rows.filter(({ studentId }) => !taken.includes(studentId));
                  if (free.length === 0) return <Nobody>{m.dorm_all_have()}</Nobody>;
                  return (
                    <Field label={m.dorm_pupil()} error={errors.studentId}>
                      <SearchSelect
                        key={group}
                        name="studentId"
                        required
                        placeholder={m.dorm_pupil_pick()}
                        onValueChange={(id) => {
                          pick(free.find(({ studentId }) => studentId === id));
                          changed();
                        }}
                        options={free.map(({ studentId, studentName }) => ({
                          value: studentId,
                          label: studentName,
                        }))}
                      />
                    </Field>
                  );
                }}
              </ListState>
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}

const Nobody = ({ children }: { children: string }) => (
  <p className="text-sm text-muted-foreground">{children}</p>
);
