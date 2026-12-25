import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

/** Works out the change. The figure stays on this screen; the record holds only what was paid. */
export function TenderedCash({ due }: { due: number }) {
  const [given, setGiven] = useState(0);
  const change = given - due;
  return (
    <div className="flex flex-col gap-2">
      <Field label={m.fee_tendered()} hint={m.fee_tendered_hint()} optional>
        <RupiahInput value={given} onValueChange={setGiven} />
      </Field>
      {given > 0 && due > 0 && (
        <output className="flex justify-between gap-3 text-sm font-medium tabular">
          {change < 0 ? (
            <span className="text-warning-ink">
              {m.fee_tendered_short({ amount: formatRupiah(-change) })}
            </span>
          ) : (
            <>
              <span>{m.fee_change_due()}</span>
              <span>{formatRupiah(change)}</span>
            </>
          )}
        </output>
      )}
    </div>
  );
}
