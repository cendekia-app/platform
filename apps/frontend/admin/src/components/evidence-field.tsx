import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { CheckField } from "./check-field";
import type { FormErrors } from "./form-dialog";

/**
 * The reference that ties a record to its proof in the evidence folder. The console makes the number and the person
 * files the proof under it, so nobody has to invent or type a UUID.
 */
export function EvidenceField({ hint, errors }: { hint: string; errors: FormErrors }) {
  const [reference] = useState(() => crypto.randomUUID());
  return (
    <div className="flex flex-col gap-3">
      <Field label={m.console_evidence()} hint={hint}>
        <Input
          name="evidenceRef"
          readOnly
          value={reference}
          onFocus={(event) => event.currentTarget.select()}
          className="font-mono text-xs"
        />
      </Field>
      <CheckField
        name="evidenceFiled"
        required
        label={m.console_evidence_filed()}
        error={errors.evidenceFiled}
      />
    </div>
  );
}
