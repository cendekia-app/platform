import type { CollectorPermit, LinkedGuardian } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { CollectorFields } from "~/components/forms/collector-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { permitOf } from "~/lib/collector";
import { formText } from "~/lib/form-text";

import { preschoolApi } from "../hooks/preschool-api";

/** Names a collector on the word of a verified guardian (0060 FR-006). */
export function AllowSheet({
  unit,
  child,
  guardians,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  child: string;
  guardians: readonly LinkedGuardian[];
  today: string;
  onSaved: (permit: CollectorPermit) => void;
  onClose: () => void;
}) {
  const [via, setVia] = useState<"in_person" | "phone">("phone");
  return (
    <FormDialog
      title={m.gate_allow()}
      description={m.gate_allow_hint()}
      submit={m.gate_allow()}
      send={(key, form) =>
        preschoolApi.allow(unit, key, child, {
          ...permitOf(form, today),
          guardianId: formText(form, "guardianId"),
          via,
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.gate_word()} error={errors.guardianId}>
            <Select
              name="guardianId"
              required
              placeholder={m.gate_word_pick()}
              defaultValue={guardians.length === 1 ? guardians[0]?.id : undefined}
              onValueChange={changed}
              options={guardians.map(({ id, name }) => ({ value: id, label: name }))}
            />
          </Field>
          <Field label={m.gate_via()}>
            <ChoiceGroup
              className="grid grid-cols-2"
              value={via}
              onValueChange={(next) => {
                setVia(next === "in_person" ? "in_person" : "phone");
                changed();
              }}
            >
              <ChoiceItem value="phone">{m.gate_phone()}</ChoiceItem>
              <ChoiceItem value="in_person">{m.gate_in_person()}</ChoiceItem>
            </ChoiceGroup>
          </Field>
          <CollectorFields today={today} errors={errors} changed={changed} />
        </>
      )}
    </FormDialog>
  );
}
