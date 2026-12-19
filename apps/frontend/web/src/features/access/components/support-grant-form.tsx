import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState, type FormEvent } from "react";

import {
  clampHours,
  maxHours,
  maxReason,
  minHours,
  reasonError,
  type SupportGrantForm,
  type SupportLevel,
} from "../model/support-grant";
import type { SupportRefusal } from "../model/support-refusal";
import { RefusalNotice } from "./refusal-notice";

type Props = {
  saving: boolean;
  refusal: SupportRefusal | null;
  onSubmit: (form: SupportGrantForm) => void;
};

/** What Cendekia's team may do while the access lasts: the level, the length (1 to 72 hours) and why. */
export function SupportGrantFormFields({ saving, refusal, onSubmit }: Props) {
  const [level, setLevel] = useState<SupportLevel>("read");
  const [hours, setHours] = useState(4);
  const [reason, setReason] = useState("");
  const [touched, setTouched] = useState(false);
  const error = touched ? reasonError(reason) : null;

  const submit = (event: FormEvent) => {
    event.preventDefault();
    setTouched(true);
    if (reasonError(reason)) return;
    onSubmit({ level, hours: clampHours(hours), reason });
  };

  return (
    <form onSubmit={submit} noValidate className="flex flex-col gap-4">
      <Field label={m.access_support_level()}>
        <ChoiceGroup value={level} onValueChange={(value) => setLevel(value as SupportLevel)}>
          <ChoiceItem value="read">
            <span className="font-medium">{m.access_support_level_read()}</span>
            <span className="block text-muted-foreground">
              {m.access_support_level_read_hint()}
            </span>
          </ChoiceItem>
          <ChoiceItem value="write">
            <span className="font-medium">{m.access_support_level_write()}</span>
            <span className="block text-muted-foreground">
              {m.access_support_level_write_hint()}
            </span>
          </ChoiceItem>
        </ChoiceGroup>
      </Field>
      <Field
        label={m.access_support_hours()}
        hint={m.access_support_hours_hint({ min: minHours, max: maxHours })}
      >
        <NumberInput value={hours} onValueChange={setHours} min={minHours} max={maxHours} />
      </Field>
      <Field label={m.access_support_reason()} error={error}>
        <Textarea
          value={reason}
          maxLength={maxReason}
          rows={3}
          placeholder={m.access_support_reason_placeholder()}
          onChange={(event) => setReason(event.target.value)}
          onBlur={() => setTouched(true)}
        />
      </Field>
      {refusal && <RefusalNotice refusal={refusal} />}
      <div>
        <Button type="submit" loading={saving}>
          {m.access_support_grant()}
        </Button>
      </div>
    </form>
  );
}
