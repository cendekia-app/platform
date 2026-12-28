import type { PocketBatchForm } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";

type Via = PocketBatchForm["via"];

/** Cash in hand or the bank account of the school. Only the treasurer has the choice (0070 FR-004). */
export function ViaField({
  label,
  value,
  onChange,
}: {
  label: string;
  value: Via;
  onChange: (via: Via) => void;
}) {
  return (
    <Field label={label}>
      <ChoiceGroup
        className="grid grid-cols-2"
        value={value}
        onValueChange={(via) => onChange(via as Via)}
      >
        <ChoiceItem value="cash">{m.cnt_cash()}</ChoiceItem>
        <ChoiceItem value="bank">{m.cnt_bank()}</ChoiceItem>
      </ChoiceGroup>
    </Field>
  );
}
