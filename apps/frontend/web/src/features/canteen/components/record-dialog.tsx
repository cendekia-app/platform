import type { PocketBatchForm, PocketPupil } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { canteenApi } from "../hooks/canteen-api";
import { type Amounts, amountOf, entriesOf, totalOf, withPupil } from "../model/batch";
import { ViaField } from "./via-field";

type Kind = PocketBatchForm["kind"];

const reasons: { kind: Kind; name: () => string }[] = [
  { kind: "allowance", name: m.cnt_out_allowance },
  { kind: "need", name: m.cnt_out_need },
  { kind: "returned", name: m.cnt_out_returned },
];

/** Records money that pupils brought, or that they get (0070 FR-004, FR-005). All of it is recorded or none. */
export function RecordDialog({
  unit,
  way,
  pupils,
  canUseBank,
  onSaved,
  onClose,
}: {
  unit: string;
  way: "in" | "out";
  pupils: readonly PocketPupil[];
  canUseBank: boolean;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Kind>(way === "in" ? "deposit" : "allowance");
  const [via, setVia] = useState<PocketBatchForm["via"]>("cash");
  const [amounts, setAmounts] = useState<Amounts>({ each: 0, own: {} });
  const [only] = pupils;
  const total = totalOf(pupils, amounts);
  const explain = kind === "need" || kind === "returned";
  const title = way === "in" ? m.cnt_in() : m.cnt_out();
  return (
    <FormDialog
      title={only && pupils.length === 1 ? m.cnt_record_for({ title, name: only.name }) : title}
      submit={total > 0 ? m.cnt_record_total({ amount: formatRupiah(total) }) : m.cnt_record()}
      send={async (key, form) => {
        const entries = entriesOf(pupils, amounts);
        try {
          await canteenApi.record(unit, key, { kind, via, note: formText(form, "note"), entries });
        } catch (error) {
          throw withPupil(error, pupils);
        }
      }}
      onSaved={() =>
        onSaved(m.cnt_recorded({ amount: formatRupiah(total), count: formatNumber(pupils.length) }))
      }
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {way === "out" && (
            <Field label={m.cnt_out_for()}>
              <ChoiceGroup
                value={kind}
                onValueChange={(next) => {
                  setKind(next as Kind);
                  changed();
                }}
              >
                {reasons.map((one) => (
                  <ChoiceItem key={one.kind} value={one.kind}>
                    {one.name()}
                  </ChoiceItem>
                ))}
              </ChoiceGroup>
            </Field>
          )}
          {canUseBank && (
            <ViaField
              label={way === "in" ? m.cnt_via_in() : m.cnt_via_out()}
              value={via}
              onChange={(next) => {
                setVia(next);
                changed();
              }}
            />
          )}
          <AmountFields
            pupils={pupils}
            amounts={amounts}
            withBalance={way === "out"}
            onChange={(next) => {
              setAmounts(next);
              changed();
            }}
          />
          <Field
            label={m.cnt_note()}
            optional={!explain}
            error={errors.note}
            hint={m.cnt_note_hint()}
          >
            <Input
              name="note"
              maxLength={200}
              required={explain}
              pattern=".*\S.*"
              title={m.form_required()}
              placeholder={explain ? m.cnt_note_example() : undefined}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function AmountFields({
  pupils,
  amounts,
  withBalance,
  onChange,
}: {
  pupils: readonly PocketPupil[];
  amounts: Amounts;
  withBalance: boolean;
  onChange: (amounts: Amounts) => void;
}) {
  const balanceOf = ({ balance }: PocketPupil) =>
    withBalance ? m.cnt_balance_is({ amount: formatRupiah(balance) }) : undefined;
  const [only] = pupils;
  return (
    <>
      <Field
        label={pupils.length === 1 ? m.cnt_amount() : m.cnt_amount_each()}
        hint={only && pupils.length === 1 && balanceOf(only)}
      >
        <RupiahInput value={amounts.each} onValueChange={(each) => onChange({ each, own: {} })} />
      </Field>
      {pupils.length > 1 && (
        <fieldset className="min-w-0">
          <legend className="mb-1.5 text-sm font-medium">
            {m.cnt_amount_own({ count: formatNumber(pupils.length) })}
          </legend>
          <ul className="max-h-72 divide-y overflow-y-auto rounded-lg px-3 ring-hairline">
            {pupils.map((pupil) => (
              <li key={pupil.studentId} className="flex items-center justify-between gap-3 py-2">
                <span className="min-w-0 text-sm">
                  <span className="block font-medium wrap-anywhere">{pupil.name}</span>
                  <span className="text-muted-foreground tabular">
                    {withBalance ? balanceOf(pupil) : pupil.className}
                  </span>
                </span>
                <RupiahInput
                  aria-label={m.cnt_amount_for({ name: pupil.name })}
                  className="w-32 shrink-0"
                  value={amountOf(amounts, pupil)}
                  onValueChange={(amount) =>
                    onChange({ ...amounts, own: { ...amounts.own, [pupil.studentId]: amount } })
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
