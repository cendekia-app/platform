import type { Club, ClubMark, ClubMeeting } from "@cendekia/api-client/affairs";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { affairsApi } from "../hooks/affairs-api";
import { marksOf } from "../model/club";

const states = (): { value: ClubMark["state"]; label: string }[] => [
  { value: "present", label: m.aff_present() },
  { value: "excused", label: m.aff_excused() },
  { value: "absent", label: m.aff_absent() },
];

/** One meeting of a club: what was done and who came. */
export function MeetingSheet({
  unit,
  club,
  meeting,
  onSaved,
  onClose,
}: {
  unit: string;
  club: Club;
  /** Absent for a new meeting. */
  meeting?: ClubMeeting;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [marks, mark] = useState(() => marksOf(club, meeting));
  return (
    <FormDialog
      title={
        meeting ? m.aff_meeting_of({ day: formatDate(new Date(meeting.day)) }) : m.aff_meeting_add()
      }
      submit={m.aff_meeting_save()}
      send={async (_, form) => {
        const day = meeting?.day ?? formText(form, "day");
        // Saving a day replaces it, so a second meeting on it would wipe the first without a word.
        if (!meeting && (await affairsApi.hasMeeting(unit, club.id, day)))
          throw new FormError(m.aff_meeting_taken());
        return affairsApi.saveMeeting(unit, club.id, day, {
          activity: formText(form, "activity"),
          marks: marks.map(({ pupil, state }) => ({ studentId: pupil.id, state })),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!meeting && (
            <Field label={m.aff_meeting_day()} error={errors.day}>
              <DatePicker name="day" required max={today} defaultValue={today} onChange={changed} />
            </Field>
          )}
          <Field label={m.aff_meeting_activity()}>
            <Input
              name="activity"
              maxLength={300}
              placeholder={m.aff_meeting_activity_example()}
              defaultValue={meeting?.activity}
            />
          </Field>
          <ul className="divide-y border-t text-sm">
            {marks.map(({ pupil, state }) => {
              const name = pupil.name || m.aff_gone();
              return (
                <li
                  key={pupil.id}
                  className="flex flex-wrap items-center justify-between gap-2 py-2.5"
                >
                  <span className="min-w-0 wrap-anywhere">{name}</span>
                  <Segmented
                    label={m.aff_meeting_attendance({ name })}
                    value={state}
                    options={states()}
                    onChange={(next) => {
                      changed();
                      mark((all) =>
                        all.map((one) =>
                          one.pupil.id === pupil.id ? { ...one, state: next } : one,
                        ),
                      );
                    }}
                  />
                </li>
              );
            })}
          </ul>
        </>
      )}
    </FormDialog>
  );
}
