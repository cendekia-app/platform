import type { LeavePlan } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { BoardingLeaveFields } from "~/components/forms/boarding-leave-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { GuardianWordFields, type WordVia } from "~/components/forms/guardian-word-fields";
import { planOf } from "~/lib/boarding-leave";
import { formText } from "~/lib/form-text";

import { boardingApi, keys } from "../hooks/boarding-api";
import { sleepersOf } from "../model/beds";

/** Records a leave on the word of a verified guardian, or a trip to a health facility that begins now. */
export function NewLeaveSheet({
  unit,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  today: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [student, setStudent] = useState("");
  const [company, setCompany] = useState<LeavePlan["company"]>("guardian");
  const [via, setVia] = useState<WordVia>("phone");
  const dormitories = useQuery({
    queryKey: keys.dormitories(unit),
    queryFn: () => boardingApi.dormitories(unit),
  });
  const withStaff = company === "staff";
  const sleepers = sleepersOf(dormitories.data?.items ?? []);
  const name = sleepers.find(({ studentId }) => studentId === student)?.studentName ?? "";
  return (
    <FormDialog
      title={m.lvo_new()}
      description={withStaff ? undefined : m.lvo_new_hint()}
      submit={withStaff ? m.lvo_staff_submit() : m.lvo_new()}
      send={(key, form) =>
        boardingApi.ask(unit, key, {
          ...planOf(form, company, today),
          studentId: student,
          ...(withStaff ? {} : { guardianId: formText(form, "guardianId"), via }),
        })
      }
      onSaved={() => onSaved(withStaff ? m.lvo_gone_saved({ name }) : m.lvo_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <ListState
          query={dormitories}
          explain={errorMessage}
          empty={
            dormitories.data && sleepers.length === 0 ? (
              <p className="text-sm text-muted-foreground">{m.lvo_no_resident()}</p>
            ) : undefined
          }
        >
          {() => (
            <>
              <Field label={m.lvo_pupil()} error={errors.studentId}>
                <SearchSelect
                  name="studentId"
                  required
                  placeholder={m.hps_pupil_pick()}
                  onValueChange={(id) => {
                    setStudent(id);
                    changed();
                  }}
                  options={sleepers.map(({ studentId, studentName, room, dormitory }) => ({
                    value: studentId,
                    label: studentName,
                    hint: m.dorm_add_to({ dormitory: dormitory.name, room: room.name }),
                  }))}
                />
              </Field>
              <BoardingLeaveFields
                today={today}
                errors={errors}
                changed={changed}
                company={company}
                onCompany={setCompany}
                withStaff
              />
              {withStaff && <Notice tone="warning" title={m.lvo_staff_notice()} />}
              {student && !withStaff && (
                <Agreement
                  key={student}
                  unit={unit}
                  student={student}
                  via={via}
                  onVia={setVia}
                  error={errors.guardianId}
                  changed={changed}
                />
              )}
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}

/** Which verified guardian agreed and how. Nobody else's word counts (0063 FR-006). */
function Agreement({
  unit,
  student,
  via,
  onVia,
  error,
  changed,
}: {
  unit: string;
  student: string;
  via: WordVia;
  onVia: (via: WordVia) => void;
  error: string | undefined;
  changed: () => void;
}) {
  const query = useQuery({
    queryKey: keys.options(unit, student),
    queryFn: () => boardingApi.options(unit, student),
    gcTime: 0,
  });
  return (
    <ListState query={query} explain={errorMessage}>
      {({ guardians }) => (
        <GuardianWordFields
          label={m.lvo_agreed()}
          guardians={guardians}
          via={via}
          onVia={onVia}
          error={error}
          changed={changed}
        />
      )}
    </ListState>
  );
}
