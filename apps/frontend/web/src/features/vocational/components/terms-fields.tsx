import type { PlacementChange, VocationalPlacementMode } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Check } from "~/components/forms/check";
import { formText } from "~/lib/form-text";
import { workModes } from "~/lib/vocational";

import { keys, vocationalApi } from "../hooks/vocational-api";

export type Terms = Omit<PlacementChange, "ends">;
const modes = Object.entries(workModes).map(([value, label]) => ({ value, label: label() }));

/** Reads what `TermsFields` holds. */
export const termsOf = (form: FormData): Terms => ({
  supervisorId: formText(form, "supervisorId"),
  mentor: formText(form, "mentor"),
  mode: formText(form, "mode") as VocationalPlacementMode,
  consent: form.has("consent"),
});

/** Who follows and guides the pupil, and how they work (0066 FR-003, FR-004). */
export function TermsFields({
  unit,
  now,
  errors,
  onChange,
}: {
  unit: string;
  now?: Terms;
  errors: Readonly<Record<string, string>>;
  onChange: () => void;
}) {
  const [mode, setMode] = useState<string>(now?.mode ?? "onsite");
  const [consent, agree] = useState(now?.consent ?? false);
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => vocationalApi.staff(unit) });
  return (
    <>
      <ListState query={staff} explain={errorMessage}>
        {(rows) => (
          <Field
            label={m.voc_supervisor()}
            hint={m.voc_supervisor_hint()}
            error={errors.supervisorId}
          >
            <SearchSelect
              name="supervisorId"
              required
              placeholder={m.hlq_teacher_pick()}
              defaultValue={now?.supervisorId}
              onValueChange={onChange}
              options={rows.map(({ id, fullName }) => ({ value: id, label: fullName }))}
            />
          </Field>
        )}
      </ListState>
      <Field label={m.pkl_mentor()} hint={m.voc_mentor_hint()} error={errors.mentor}>
        <Input name="mentor" required maxLength={120} pattern=".*\S.*" defaultValue={now?.mentor} />
      </Field>
      <Field label={m.pkl_mode()} error={errors.mode}>
        <Select
          name="mode"
          required
          value={mode}
          options={modes}
          onValueChange={(next) => {
            setMode(next);
            onChange();
          }}
        />
      </Field>
      {mode !== "onsite" && (
        <>
          <Check
            label={m.voc_consent()}
            checked={consent}
            onChange={(on) => {
              agree(on);
              onChange();
            }}
          />
          {consent && <input type="hidden" name="consent" value="yes" />}
        </>
      )}
    </>
  );
}
