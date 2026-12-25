import type {
  Grant,
  GrantAmounts,
  GrantFormProgramme,
  GrantList,
} from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";

import { grantApi } from "../hooks/quality-api";
import { grantName } from "../model/grant";

/** Adds the grant of a year, or changes the money of a draft. Year and programme stay once it is made. */
export function GrantDialog({
  unit,
  list,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  list?: GrantList;
  one?: Grant;
  onSaved: (saved: Grant) => void;
  onClose: () => void;
}) {
  const now = Number((list?.today ?? "").slice(0, 4));
  const [year, setYear] = useState(now);
  const [programme, setProgramme] = useState<GrantFormProgramme>("regular");
  // The kind of school rarely changes, so a new year starts from what the last one said.
  const [amounts, setAmounts] = useState<GrantAmounts>(() => {
    const from = one ?? { granted: 0, carried: 0, stateSchool: !!list?.items[0]?.stateSchool };
    return { granted: from.granted, carried: from.carried, stateSchool: from.stateSchool };
  });
  return (
    <FormDialog
      title={one ? m.bos_edit() : m.bos_add()}
      description={one && grantName(one)}
      submit={m.acc_save()}
      send={(key) =>
        one
          ? grantApi.save(unit, one, amounts)
          : grantApi.add(unit, key, { year, programme, ...amounts })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!one && (
            <div className="grid gap-5 sm:grid-cols-[1fr_8rem]">
              <Field label={m.bos_programme()}>
                <Select
                  value={programme}
                  onValueChange={(next) => {
                    changed();
                    setProgramme(next as GrantFormProgramme);
                  }}
                  options={(list?.programmes ?? []).map(({ programme: value, title }) => ({
                    value,
                    label: title,
                  }))}
                />
              </Field>
              <Field label={m.bos_year()}>
                <Select
                  value={String(year)}
                  onValueChange={(next) => {
                    changed();
                    setYear(Number(next));
                  }}
                  options={[now + 1, now, now - 1].map((value) => ({
                    value: String(value),
                    label: String(value),
                  }))}
                />
              </Field>
            </div>
          )}
          <AmountFields
            {...{ errors, amounts }}
            onChange={(part) => {
              changed();
              setAmounts((old) => ({ ...old, ...part }));
            }}
          />
        </>
      )}
    </FormDialog>
  );
}

function AmountFields({
  amounts: { stateSchool, granted, carried },
  errors,
  onChange,
}: {
  amounts: GrantAmounts;
  errors: FormErrors;
  onChange: (part: Partial<GrantAmounts>) => void;
}) {
  return (
    <>
      <Field label={m.bos_owner()} hint={m.bos_owner_hint()}>
        <Segmented
          fill
          label={m.bos_owner()}
          value={stateSchool ? "state" : "private"}
          onChange={(next) => onChange({ stateSchool: next === "state" })}
          options={[
            { value: "private", label: m.bos_private() },
            { value: "state", label: m.bos_state() },
          ]}
        />
      </Field>
      <Field label={m.bos_granted()} hint={m.bos_granted_hint()} error={errors.granted}>
        <RupiahInput
          name="granted"
          required
          value={granted}
          onValueChange={(next) => onChange({ granted: next })}
        />
      </Field>
      <Field label={m.bos_carried()} hint={m.bos_carried_hint()}>
        <RupiahInput value={carried} onValueChange={(next) => onChange({ carried: next })} />
      </Field>
    </>
  );
}
