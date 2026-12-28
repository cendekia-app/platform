import {
  CounsellingFormField,
  type CounsellingFile,
  type CounsellingNote,
} from "@cendekia/api-client/affairs";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { affairsApi } from "../hooks/affairs-api";
import { guidanceFields } from "../model/counselling";
import { PupilField } from "./pupil-fields";

/** Writes a note about a meeting with a pupil, or corrects one's own. */
export function NoteSheet({
  unit,
  studentId,
  note,
  onSaved,
  onClose,
}: {
  unit: string;
  /** The pupil when the note continues an open file; asked for otherwise. */
  studentId?: string;
  note?: CounsellingNote;
  onSaved: (file: CounsellingFile) => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [field, setField] = useState(note?.field ?? CounsellingFormField.personal);
  return (
    <FormDialog
      title={note ? m.aff_bk_edit() : m.aff_bk_add()}
      submit={m.aff_bk_save()}
      send={(key, form) => {
        const followUpOn = formText(form, "followUpOn");
        const text = {
          heldOn: formText(form, "heldOn"),
          field,
          note: formText(form, "note"),
          followUp: formText(form, "followUp"),
          ...(followUpOn ? { followUpOn } : {}),
        };
        return note
          ? affairsApi.saveNote(unit, note, text)
          : affairsApi.addNote(unit, key, {
              ...text,
              studentId: studentId ?? formText(form, "studentId"),
            });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!note && !studentId && (
            <PupilField unit={unit} error={errors.studentId} onChange={changed} />
          )}
          <Field label={m.aff_bk_held()} error={errors.heldOn}>
            <DatePicker
              name="heldOn"
              required
              max={today}
              defaultValue={note?.heldOn ?? today}
              onChange={changed}
            />
          </Field>
          <div className="flex flex-col items-start gap-1.5">
            <span className="text-sm font-medium">{m.aff_bk_field()}</span>
            <Segmented
              label={m.aff_bk_field()}
              value={field}
              onChange={(next) => {
                changed();
                setField(next);
              }}
              options={Object.values(CounsellingFormField).map((value) => ({
                value,
                label: guidanceFields[value](),
              }))}
            />
          </div>
          <Field label={m.aff_bk_note()} error={errors.note}>
            <Textarea name="note" required rows={6} maxLength={10_000} defaultValue={note?.note} />
          </Field>
          <Field label={m.aff_bk_follow()}>
            <Textarea name="followUp" maxLength={2000} defaultValue={note?.followUp} />
          </Field>
          <Field label={m.aff_bk_follow_on()}>
            <DatePicker
              name="followUpOn"
              clearable
              defaultValue={note?.followUpOn}
              onChange={changed}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
