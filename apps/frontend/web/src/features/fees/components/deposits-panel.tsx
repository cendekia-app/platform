import type { FeeDeposit, FeeDepositCreate } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage, FormError } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";

import { bankAccounts, cash, deposits, recordDeposit } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { reference } from "../model/payment";
import { shortDay } from "../model/periods";
import { options, streams } from "../model/words";
import { FeeList, useListView, useRefresh } from "./fee-list";

const columns: DataColumn[] = [
  { label: m.fee_deposit_ref(), main: true },
  { label: m.fee_stream(), width: "w-36", hide: "@2xl" },
  { label: m.fee_date(), width: "w-28", hide: "@md" },
  { label: m.fee_amount(), width: "w-32", align: "right", strong: true },
];

/** Fee cash paid into the bank, each slip once. */
export function DepositsPanel({ unit, can }: { unit: string; can: Access }) {
  const list = useListView<"all">("all");
  const refresh = useRefresh(unit);
  const [adding, setAdding] = useState(false);
  return (
    <>
      <FeeList<FeeDeposit, "all">
        name="deposits"
        unit={unit}
        list={list}
        load={(_, cursor) => deposits(unit, cursor)}
        viewLabel={m.fee_deposits()}
        views={[]}
        actions={
          can.deposit && (
            <Button variant="primary" onClick={() => setAdding(true)}>
              <PlusIcon aria-hidden />
              {m.fee_deposit_new()}
            </Button>
          )
        }
        columns={columns}
        row={(row) => ({
          key: row.id,
          cells: [
            <span key="ref" className="truncate">
              {row.reference}
            </span>,
            streams[row.stream](),
            shortDay(row.businessDate),
            formatRupiah(row.amount),
          ],
        })}
        empty={{ title: m.fee_deposit_none() }}
      />
      {adding && (
        <DepositForm
          unit={unit}
          onClose={() => setAdding(false)}
          onSaved={() => {
            toast.success(m.fee_deposit_saved());
            setAdding(false);
            refresh();
          }}
        />
      )}
    </>
  );
}

function DepositForm({
  unit,
  onSaved,
  onClose,
}: {
  unit: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [stream, setStream] = useState<FeeDepositCreate["stream"]>("fees");
  const [amount, setAmount] = useState(0);
  const query = useQuery({
    queryKey: ["fees", unit, "deposit-form"],
    queryFn: async () => {
      const [banks, pockets] = await Promise.all([bankAccounts(unit), cash(unit)]);
      return { banks, safes: pockets.filter(({ kind }) => kind === "safe") };
    },
    gcTime: 0,
  });
  const available = query.data?.safes.find((safe) => safe.stream === stream)?.balance ?? 0;
  return (
    <FormDialog
      title={m.fee_deposit_new()}
      submit={m.fee_deposit_save()}
      onClose={onClose}
      onSaved={onSaved}
      send={async (key, form) => {
        if (amount > available) throw new FormError(m.fee_deposit_over());
        return recordDeposit(unit, key, {
          stream,
          amount,
          bankAccountId: form.get("bank") as string,
          reference: reference(form.get("reference") as string),
        });
      }}
    >
      {(errors, changed) => (
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data?.banks.length === 0 ? (
              <p className="text-sm text-muted-foreground">{m.fee_bank_none()}</p>
            ) : undefined
          }
        >
          {({ banks }) => (
            <>
              <div className="flex flex-col gap-1.5">
                <span className="text-sm font-medium">{m.fee_stream()}</span>
                <Segmented
                  fill
                  label={m.fee_stream()}
                  value={stream}
                  onChange={(to) => {
                    changed();
                    setStream(to);
                  }}
                  options={options(streams)}
                />
              </div>
              <Field
                label={m.fee_deposit_amount()}
                hint={m.fee_deposit_available({ amount: formatRupiah(available) })}
                error={errors.amount ?? (amount > available ? m.fee_deposit_over() : undefined)}
              >
                <RupiahInput name="amount" required value={amount} onValueChange={setAmount} />
              </Field>
              <Field label={m.fee_bank()} error={errors.bank}>
                <Select
                  name="bank"
                  required
                  defaultValue={banks.length === 1 ? banks[0]?.id : undefined}
                  placeholder={m.search_select_prompt()}
                  options={banks.map(({ id, label }) => ({ value: id, label }))}
                />
              </Field>
              <Field label={m.fee_deposit_ref()} error={errors.reference}>
                <Input name="reference" required maxLength={64} pattern=".*[A-Za-z0-9].*" />
              </Field>
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}
