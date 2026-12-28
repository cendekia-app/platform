import type { Letter, LetterForm } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { officeApi } from "../hooks/office-api";
import { kindLabel } from "../model/letter";

type Kind = LetterForm["kind"];
const kinds: Kind[] = ["letter", "certificate"];

/** Writes a letter or a certificate about a pupil, or changes a draft. */
export function LetterSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: Letter;
  onSaved: (letter: Letter) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Kind>(one?.kind ?? "letter");
  const [pupil, pick] = useState<Found | undefined>(
    one?.pupil && { id: one.pupil.id, name: one.pupil.name },
  );
  const about = kind === "certificate";
  const start = one?.kind === kind ? one : undefined;
  return (
    <FormDialog
      wide
      title={one ? m.ofc_letter_edit() : m.ofc_letter_add()}
      submit={m.ofc_save_draft()}
      send={async (key, form) => {
        if (about && !pupil) throw new FormError(m.ofc_pick_pupil());
        const body: LetterForm = {
          kind,
          subject: formText(form, "subject"),
          addressee: formText(form, "addressee"),
          attachment: formText(form, "attachment"),
          body: formText(form, "body"),
          ...(about && pupil ? { studentId: pupil.id } : {}),
        };
        return one ? officeApi.saveLetter(unit, one, body) : officeApi.addLetter(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Segmented<Kind>
            fill
            label={m.ofc_kind()}
            value={kind}
            onChange={(next) => {
              changed();
              setKind(next);
            }}
            options={kinds.map((value) => ({ value, label: kindLabel[value]() }))}
          />
          {about ? (
            <PersonPicker
              source={["office", unit]}
              find={async (term) =>
                (await officeApi.pupils(unit, term, "active")).items.map(
                  ({ id, fullName, nis }) => ({ id, name: fullName, note: nis }),
                )
              }
              label={m.aff_pupil()}
              placeholder={m.enrol_search()}
              picked={pupil}
              onPick={(next) => {
                changed();
                pick(next);
              }}
            />
          ) : (
            <Field label={m.ofc_to()} error={errors.addressee} hint={m.ofc_to_hint()}>
              <Textarea
                name="addressee"
                required
                rows={3}
                maxLength={300}
                placeholder={m.ofc_to_example()}
                defaultValue={start?.addressee}
              />
            </Field>
          )}
          {/* A new kind starts with its own words. */}
          <div key={kind} className="contents">
            <Field label={about ? m.ofc_title() : m.ofc_subject()} error={errors.subject}>
              <Input
                name="subject"
                required
                maxLength={200}
                pattern=".*\S.*"
                placeholder={about ? undefined : m.ofc_subject_example()}
                defaultValue={start?.subject ?? (about ? m.ofc_certificate_title() : undefined)}
              />
            </Field>
            {!about && (
              <Field label={m.ofc_attachment()}>
                <Input
                  name="attachment"
                  maxLength={100}
                  placeholder={m.ofc_attachment_example()}
                  defaultValue={start?.attachment}
                />
              </Field>
            )}
            <Field
              label={m.ofc_body()}
              error={errors.body}
              hint={about ? m.ofc_body_certificate_hint() : m.ofc_body_hint()}
            >
              <Textarea
                name="body"
                required
                rows={about ? 6 : 12}
                maxLength={10_000}
                defaultValue={
                  start?.body ?? (about ? m.ofc_certificate_body() : m.ofc_letter_body())
                }
              />
            </Field>
          </div>
        </>
      )}
    </FormDialog>
  );
}
