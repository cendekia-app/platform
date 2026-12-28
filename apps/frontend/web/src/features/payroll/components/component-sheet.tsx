import type { PayComponent } from "@cendekia/api-client/payroll";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { payApi } from "../hooks/pay-api";
import { kindLabel, kinds } from "../model/words";

const hints: Record<PayComponent["kind"], () => string> = {
  fixed: m.pay_kind_fixed_hint,
  variable: m.pay_kind_variable_hint,
  lesson: m.pay_kind_lesson_hint,
  deduction: m.pay_kind_deduction_hint,
  zakat: m.pay_kind_zakat_hint,
};

/** Adds a pay component, or renames one. Its kind stays, because slips were calculated with it. */
export function ComponentSheet({
  unit,
  component,
  onSaved,
  onClose,
}: {
  unit: string;
  component?: PayComponent;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [kind, pick] = useState<PayComponent["kind"]>(component?.kind ?? "fixed");
  const [archived, archive] = useState(component?.archived ?? false);
  return (
    <FormDialog<PayComponent>
      title={component ? m.pay_edit_component() : m.pay_add_component()}
      submit={m.pay_save()}
      send={(key, form) => {
        const name = formText(form, "name");
        return component
          ? payApi.saveComponent(unit, component, { name, archived })
          : payApi.addComponent(unit, key, { name, kind });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.pay_component_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={100}
              pattern=".*\S.*"
              defaultValue={component?.name}
              placeholder={m.pay_component_example()}
            />
          </Field>
          <Field label={m.pay_kind()} hint={hints[kind]()}>
            <Select
              value={kind}
              disabled={component !== undefined}
              options={kinds.map((value) => ({ value, label: kindLabel[value]() }))}
              onValueChange={(next) => {
                changed();
                pick(kinds.find((one) => one === next) ?? kind);
              }}
            />
          </Field>
          {component && (
            <Check
              label={m.pay_archived()}
              checked={archived}
              onChange={(next) => {
                changed();
                archive(next);
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
