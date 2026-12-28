import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";

import { type Amounts, amountOf } from "~/lib/batch-amounts";

/** Somebody who gets an amount. */
export type Payee = { key: string; name: string; about: string };

/** One amount for everybody that was picked, which can be changed for each (0070 UX-004, 0071 UX-003). */
export function AmountFields({
  people,
  amounts,
  onChange,
}: {
  people: readonly Payee[];
  amounts: Amounts;
  onChange: (amounts: Amounts) => void;
}) {
  const [only] = people;
  return (
    <>
      <Field
        label={people.length === 1 ? m.cnt_amount() : m.cnt_amount_each()}
        hint={people.length === 1 && only?.about}
      >
        <RupiahInput value={amounts.each} onValueChange={(each) => onChange({ each, own: {} })} />
      </Field>
      {people.length > 1 && (
        <fieldset className="min-w-0">
          <legend className="mb-1.5 text-sm font-medium">
            {m.cnt_amount_own({ count: formatNumber(people.length) })}
          </legend>
          <ul className="max-h-72 divide-y overflow-y-auto rounded-lg px-3 ring-hairline">
            {people.map((one) => (
              <li key={one.key} className="flex items-center justify-between gap-3 py-2">
                <span className="min-w-0 text-sm">
                  <span className="block font-medium wrap-anywhere">{one.name}</span>
                  <span className="text-muted-foreground tabular">{one.about}</span>
                </span>
                <RupiahInput
                  aria-label={m.cnt_amount_for({ name: one.name })}
                  className="w-32 shrink-0"
                  value={amountOf(amounts, one)}
                  onValueChange={(amount) =>
                    onChange({ ...amounts, own: { ...amounts.own, [one.key]: amount } })
                  }
                />
              </li>
            ))}
          </ul>
        </fieldset>
      )}
    </>
  );
}
