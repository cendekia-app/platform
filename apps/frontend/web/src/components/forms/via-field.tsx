import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";

type Via = "cash" | "bank";

/** Cash in hand or the bank account. */
export function ViaField({
  label,
  bank = m.cnt_bank(),
  value,
  onChange,
}: {
  label: string;
  /** Whose account it is, where it is not the school's. */
  bank?: string;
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
        <ChoiceItem value="bank">{bank}</ChoiceItem>
      </ChoiceGroup>
    </Field>
  );
}
