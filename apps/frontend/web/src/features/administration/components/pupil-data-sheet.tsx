import type { Graduate } from "@cendekia/api-client/administration";
import type { StudentIdentityCheck, UpdateStudentRequest } from "@cendekia/api-client/people";
import { nisnInput } from "@cendekia/core/identity";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { hasValue } from "~/lib/has-value";

import { officeApi } from "../hooks/office-api";

type Source = StudentIdentityCheck["source"];
/** Where the ministry publishes NISN. Only a number that was checked there goes on a document. */
const sources: Partial<Record<Source, () => string>> = {
  nisn_reference: m.ofc_nisn_site,
  verval_pd: m.ofc_nisn_verval,
};

/** Adds what a pupil's record lacks for their documents, on the record itself. */
export function PupilDataSheet({
  unit,
  one: { pupil, missing },
  onSaved,
  onClose,
}: {
  unit: string;
  one: Graduate;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [source, setSource] = useState<Source>();
  const needsNisn = missing.includes("nisn");
  return (
    <FormSheet
      title={pupil.name}
      submit={m.ofc_save()}
      send={async (_, form) => {
        if (needsNisn && !source) throw new FormError(m.ofc_nisn_pick_source());
        const patch: Partial<UpdateStudentRequest> = {
          ...(missing.includes("birth") ? { birthPlace: formText(form, "birthPlace") } : {}),
          ...(needsNisn && source
            ? {
                nisn: formText(form, "nisn"),
                identityChecks: [
                  {
                    kind: "nisn",
                    source,
                    checkedOn: formText(form, "checkedOn"),
                    result: "confirmed",
                  },
                ],
              }
            : {}),
        };
        if (!hasValue(patch)) throw new FormError(m.ofc_incomplete());
        return officeApi.completePupil(unit, pupil.id, patch);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {missing.includes("birth") && (
            <Field label={m.pupil_birthplace()} error={errors.birthPlace}>
              <Input
                name="birthPlace"
                required
                maxLength={100}
                pattern=".*\S.*"
                defaultValue={pupil.birthPlace}
              />
            </Field>
          )}
          {needsNisn && (
            <>
              <Field label={m.pupil_nisn()} error={errors.nisn}>
                <Input
                  name="nisn"
                  required
                  inputMode="numeric"
                  {...nisnInput}
                  title={m.ofc_nisn_invalid()}
                />
              </Field>
              <Field label={m.ofc_nisn_source()} hint={m.ofc_nisn_source_hint()}>
                <Select
                  value={source ?? ""}
                  placeholder={m.ofc_pick()}
                  options={Object.entries(sources).map(([value, label]) => ({
                    value,
                    label: label(),
                  }))}
                  onValueChange={(value) => {
                    changed();
                    setSource((Object.keys(sources) as Source[]).find((known) => known === value));
                  }}
                />
              </Field>
              <Field label={m.ofc_nisn_checked_on()} error={errors.checkedOn}>
                <DatePicker
                  name="checkedOn"
                  required
                  max={today}
                  defaultValue={today}
                  onChange={changed}
                />
              </Field>
            </>
          )}
        </>
      )}
    </FormSheet>
  );
}
