import type { Employee, StaffContract, StaffContractForm } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { hrApi } from "../hooks/hr-api";
import { paperLabel } from "../model/employee";

type Kind = StaffContractForm["kind"];
const kinds: Kind[] = ["contract", "decree"];

/** Records a contract or a decree, or corrects one. */
export function PaperSheet({
  unit,
  staffId,
  paper,
  onSaved,
  onClose,
}: {
  unit: string;
  staffId: string;
  paper?: StaffContract;
  onSaved: (next: Employee) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Kind>(paper?.kind ?? "contract");
  const [startsOn, setStart] = useState(paper?.startsOn ?? "");
  const contract = kind === "contract";
  return (
    <FormDialog
      title={paper ? paperLabel[paper.kind]() : m.hr_add_paper()}
      submit={m.hr_save()}
      send={(key, form) => {
        const endsOn = formText(form, "endsOn");
        const body: StaffContractForm = {
          kind,
          number: formText(form, "number"),
          duty: formText(form, "duty"),
          startsOn,
          ...(endsOn ? { endsOn } : {}),
        };
        return paper
          ? hrApi.savePaper(unit, paper, body)
          : hrApi.addPaper(unit, key, staffId, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Segmented<Kind>
            fill
            label={m.hr_paper_kind()}
            value={kind}
            onChange={(next) => {
              changed();
              setKind(next);
            }}
            options={kinds.map((value) => ({ value, label: paperLabel[value]() }))}
          />
          <Field label={m.hr_number()}>
            <Input name="number" maxLength={100} defaultValue={paper?.number} />
          </Field>
          <Field label={m.hr_duty()}>
            <Input
              name="duty"
              maxLength={150}
              placeholder={m.hr_duty_example()}
              defaultValue={paper?.duty}
            />
          </Field>
          <Field label={m.hr_starts_on()} error={errors.startsOn}>
            <DatePicker
              name="startsOn"
              required
              value={startsOn}
              onChange={(next) => {
                changed();
                setStart(next);
              }}
            />
          </Field>
          <Field
            label={m.hr_ends_on()}
            error={errors.endsOn}
            hint={contract ? undefined : m.hr_ends_on_optional()}
          >
            <DatePicker
              key={kind}
              name="endsOn"
              required={contract}
              clearable={!contract}
              min={startsOn || undefined}
              defaultValue={paper?.endsOn}
              onChange={changed}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
