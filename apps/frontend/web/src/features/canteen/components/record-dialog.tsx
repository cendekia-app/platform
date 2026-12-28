import type { PocketBatchForm, PocketPupil } from "@cendekia/api-client/canteen";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { AmountFields } from "~/components/forms/amount-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { ViaField } from "~/components/forms/via-field";
import { type Amounts, entriesOf, totalOf, withPerson } from "~/lib/batch-amounts";
import { formText } from "~/lib/form-text";

import { canteenApi } from "../hooks/canteen-api";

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
  const people = pupils.map(({ studentId, name, className, balance }) => ({
    key: studentId,
    name,
    about:
      way === "out"
        ? m.cnt_balance_is({ amount: formatRupiah(balance) })
        : pupils.length > 1
          ? className
          : "",
  }));
  const total = totalOf(people, amounts);
  const explain = kind === "need" || kind === "returned";
  const title = way === "in" ? m.cnt_in() : m.cnt_out();
  return (
    <FormDialog
      title={only && pupils.length === 1 ? m.cnt_record_for({ title, name: only.name }) : title}
      submit={total > 0 ? m.cnt_record_total({ amount: formatRupiah(total) }) : m.cnt_record()}
      send={async (key, form) => {
        const entries = entriesOf(people, amounts).map(({ key: studentId, amount }) => ({
          studentId,
          amount,
        }));
        try {
          await canteenApi.record(unit, key, { kind, via, note: formText(form, "note"), entries });
        } catch (error) {
          throw withPerson(error, people);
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
            people={people}
            amounts={amounts}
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
