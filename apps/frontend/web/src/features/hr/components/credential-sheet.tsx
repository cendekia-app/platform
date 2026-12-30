import type { StaffCredential, StaffCredentialForm } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { hrApi, keys } from "../hooks/hr-api";
import { credentialLabel } from "../model/credentials";

type Kind = StaffCredentialForm["kind"];
const kinds: Kind[] = ["superior", "health", "employment"];
export function CredentialSheet({
  unit,
  staffId,
  record,
  onSaved,
  onClose,
}: {
  unit: string;
  staffId: string;
  record: StaffCredential | undefined;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Kind>(record?.kind ?? "superior");
  const [superiorId, pick] = useState(record?.superiorId ?? "");
  const [startsOn, setStart] = useState(record?.startsOn ?? "");
  const people = useQuery({
    queryKey: keys.employees(unit),
    queryFn: () => hrApi.employees(unit),
    enabled: kind === "superior",
  });
  const choices = (people.data?.items ?? [])
    .filter((p) => p.staffId !== staffId)
    .map((p) => ({ value: p.staffId, label: p.name }));
  // A superior who has left is not in the list, but the line can still be closed.
  if (record?.superiorId && !choices.some((c) => c.value === record.superiorId))
    choices.push({ value: record.superiorId, label: record.superiorName ?? m.hr_superior() });
  return (
    <FormDialog
      title={record ? credentialLabel[kind]() : m.hr_add_credential()}
      submit={m.hr_save()}
      onSaved={onSaved}
      onClose={onClose}
      send={(_, form) => {
        const endsOn = formText(form, "endsOn");
        const number = formText(form, "number");
        if (kind === "superior" && !superiorId) throw new FormError(m.hr_pick_person());
        if (kind !== "superior" && (!record || number) && !/^[a-zA-Z0-9]{5,32}$/.test(number))
          throw new FormError(m.hr_invalid_number());
        return hrApi.saveCredential(unit, staffId, record?.version ?? 1, {
          kind,
          startsOn,
          ...(endsOn ? { endsOn } : {}),
          ...(kind === "superior" ? { superiorId } : number ? { number } : {}),
        });
      }}
    >
      {(errors, changed) => (
        <>
          {!record && (
            <Field label={m.hr_credential_kind()}>
              <Select
                value={kind}
                options={kinds.map((value) => ({ value, label: credentialLabel[value]() }))}
                onValueChange={(value) => {
                  changed();
                  setKind(kinds.find((k) => k === value) ?? kind);
                }}
              />
            </Field>
          )}
          {kind === "superior" ? (
            <Field
              label={m.hr_superior()}
              error={people.error ? errorMessage(people.error) : errors.superiorId}
            >
              <SearchSelect
                placeholder={m.hr_pick_person()}
                value={superiorId}
                onValueChange={(next) => {
                  changed();
                  pick(next);
                }}
                options={choices}
              />
            </Field>
          ) : (
            <Field
              label={m.hr_bpjs_number()}
              hint={record ? m.hr_replace_number() : undefined}
              error={errors.number}
            >
              <Input name="number" autoComplete="off" maxLength={32} required={!record} />
            </Field>
          )}
          <Field label={m.hr_starts_on()} error={errors.startsOn}>
            <DatePicker
              name="startsOn"
              disabled={!!record}
              required
              value={startsOn}
              onChange={(next) => {
                changed();
                setStart(next);
              }}
            />
          </Field>
          <Field label={m.hr_ends_on()} error={errors.endsOn}>
            <DatePicker
              name="endsOn"
              clearable
              min={startsOn || undefined}
              defaultValue={record?.endsOn}
              onChange={changed}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
