import type { CoopCash, CoopMoneyForm } from "@cendekia/api-client/coop";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { ViaField } from "~/components/forms/via-field";
import { formText } from "~/lib/form-text";

import { coopApi } from "../hooks/coop-api";
import { movementNames } from "../model/words";

type Kind = CoopMoneyForm["kind"];

/** Records an expense, income, the use of a fund, or money that moved between hands and the bank. */
export function PaymentDialog({
  unit,
  cash: { pots, funds },
  onSaved,
  onClose,
}: {
  unit: string;
  cash: CoopCash;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Kind>("expense");
  const [via, setVia] = useState<"cash" | "bank">("cash");
  const [amount, setAmount] = useState(0);
  const others = pots.filter(({ mine, amount: held }) => !mine && held > 0);
  const kinds: Kind[] = [
    "expense",
    "income",
    ...(funds.length > 0 ? (["fund_use"] as const) : []),
    ...(others.length > 0 ? (["handover"] as const) : []),
    "to_bank",
    "from_bank",
  ];
  const between = kind === "handover" || kind === "to_bank" || kind === "from_bank";
  return (
    <FormDialog
      title={m.cps_pay()}
      submit={amount > 0 ? m.cnt_record_total({ amount: formatRupiah(amount) }) : m.cnt_record()}
      send={async (key, form) => {
        if (amount <= 0) throw new FormError(m.cnt_amount_first());
        await coopApi.pay(unit, key, {
          kind,
          amount,
          note: between ? "" : formText(form, "note"),
          ...(between ? {} : { via }),
          ...(kind === "handover" ? { fromStaffId: formText(form, "fromStaffId") } : {}),
          ...(kind === "fund_use" ? { fundId: formText(form, "fundId") } : {}),
        });
      }}
      onSaved={() => onSaved(m.cps_paid_saved({ amount: formatRupiah(amount) }))}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.cps_pay_kind()}>
            <Select
              value={kind}
              onValueChange={(next) => {
                setKind(next as Kind);
                changed();
              }}
              options={kinds.map((one) => ({ value: one, label: movementNames[one]() }))}
            />
          </Field>
          {kind === "handover" && (
            <HolderField
              label={m.cnt_from_whom()}
              error={errors.fromStaffId}
              name="fromStaffId"
              placeholder={m.cnt_staff_pick()}
              onChange={changed}
              holders={others.map(({ staffId, staffName, amount: held }) => ({
                id: staffId,
                name: staffName,
                amount: held,
              }))}
            />
          )}
          {kind === "fund_use" && (
            <HolderField
              label={m.cps_which_fund()}
              error={errors.fundId}
              name="fundId"
              placeholder={m.cps_fund_pick()}
              onChange={changed}
              holders={funds}
            />
          )}
          {!between && (
            <ViaField
              label={kind === "income" ? m.cnt_via_in() : m.cnt_via_out()}
              bank={m.cps_bank()}
              value={via}
              onChange={(next) => {
                setVia(next);
                changed();
              }}
            />
          )}
          <Field label={m.cnt_amount()}>
            <RupiahInput
              value={amount}
              onValueChange={(next) => {
                setAmount(next);
                changed();
              }}
            />
          </Field>
          {!between && (
            <Field label={m.cps_what_for()} error={errors.note}>
              <Input
                name="note"
                required
                maxLength={200}
                pattern=".*\S.*"
                title={m.form_required()}
                placeholder={m.cps_what_for_example()}
              />
            </Field>
          )}
        </>
      )}
    </FormDialog>
  );
}

/** Picks who or what holds the money, with how much it is. */
const HolderField = ({
  label,
  error,
  name,
  placeholder,
  holders,
  onChange,
}: {
  label: string;
  error?: string;
  name: string;
  placeholder: string;
  holders: readonly { id: string; name: string; amount: number }[];
  onChange: () => void;
}) => (
  <Field label={label} error={error}>
    <Select
      name={name}
      required
      placeholder={placeholder}
      onValueChange={onChange}
      options={holders.map((one) => ({
        value: one.id,
        label: one.name,
        hint: formatRupiah(one.amount),
      }))}
    />
  </Field>
);
