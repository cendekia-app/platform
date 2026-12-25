import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { bankAccounts } from "../hooks/fees-api";
import { reference } from "../model/payment";

export type Source = {
  channel: "cash" | "bank_transfer";
  receivedOn: string;
  bankAccountId: string | undefined;
  bankReference: string;
  checked: boolean;
};
export const startSource = (): Source => ({
  channel: "cash",
  receivedOn: formatIsoDate(new Date()),
  bankAccountId: undefined,
  bankReference: "",
  checked: false,
});

/** Where the money came from, as the server takes it. Cash is always received today. */
export function sourceBody(source: Source) {
  if (source.channel === "cash")
    return { channel: source.channel, receivedOn: formatIsoDate(new Date()) };
  const bankCreditReference = reference(source.bankReference);
  if (!source.bankAccountId || !bankCreditReference) throw new FormError(m.fee_bank_check_needed());
  if (!source.checked) throw new FormError(m.fee_bank_check_needed());
  return {
    channel: source.channel,
    receivedOn: source.receivedOn,
    bankAccountId: source.bankAccountId,
    bankCreditReference,
    // The line on the bank statement is the evidence the school keeps.
    evidenceReference: bankCreditReference,
    bankCreditChecked: true,
  };
}

/** Cash, or a transfer someone has seen on the school's bank statement. Only a treasurer records transfers. */
export function MoneySource({
  unit,
  source,
  onChange,
  bank,
  errors,
}: {
  unit: string;
  source: Source;
  onChange: (patch: Partial<Source>) => void;
  bank: boolean;
  errors: Readonly<Record<string, string>>;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const transfer = source.channel === "bank_transfer";
  const accounts = useQuery({
    queryKey: ["fees", unit, "bank-accounts"],
    queryFn: () => bankAccounts(unit),
    enabled: transfer,
  });
  if (!bank) return null;
  return (
    <>
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-medium">{m.fee_channel()}</span>
        <Segmented
          fill
          label={m.fee_channel()}
          value={source.channel}
          onChange={(channel) => onChange({ channel })}
          options={[
            { value: "cash", label: m.fee_channel_cash() },
            { value: "bank_transfer", label: m.fee_channel_transfer() },
          ]}
        />
      </div>
      {transfer && (
        <ListState
          query={accounts}
          explain={errorMessage}
          empty={
            accounts.data?.length === 0 ? (
              <p className="text-sm text-muted-foreground">{m.fee_bank_none()}</p>
            ) : undefined
          }
        >
          {(rows) => (
            <>
              <Field label={m.fee_bank()} error={errors.bank}>
                <Select
                  name="bank"
                  required
                  placeholder={m.search_select_prompt()}
                  value={source.bankAccountId}
                  onValueChange={(bankAccountId) => onChange({ bankAccountId })}
                  options={rows.map(({ id, label }) => ({ value: id, label }))}
                />
              </Field>
              <Field label={m.fee_received_on()} error={errors.receivedOn}>
                <DatePicker
                  name="receivedOn"
                  required
                  max={today}
                  value={source.receivedOn}
                  onChange={(receivedOn) => onChange({ receivedOn })}
                />
              </Field>
              <Field
                label={m.fee_bank_ref()}
                hint={m.fee_bank_ref_hint()}
                error={errors.bankReference}
              >
                <Input
                  name="bankReference"
                  required
                  maxLength={64}
                  pattern=".*[A-Za-z0-9].*"
                  value={source.bankReference}
                  onChange={(event) => onChange({ bankReference: event.target.value })}
                />
              </Field>
              <label className="flex min-h-11 items-center gap-2.5 text-sm">
                <Checkbox
                  checked={source.checked}
                  onCheckedChange={(on) => onChange({ checked: on === true })}
                />
                {m.fee_bank_checked()}
              </label>
            </>
          )}
        </ListState>
      )}
    </>
  );
}
