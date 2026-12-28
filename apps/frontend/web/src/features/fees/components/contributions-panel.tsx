import type { FeeReceipt } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";
import { toast } from "sonner";

import { FormDialog } from "~/components/forms/form-sheet";

import { recordContribution } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { useRefresh } from "./fee-list";
import { MoneySource, sourceBody, startSource } from "./money-source";
import { ReceiptSheet } from "./receipt-sheet";
import { ReceiptsPanel } from "./receipts-panel";

/** Voluntary money in a stream of its own: no target, no pupil, nothing owed. */
export function ContributionsPanel({ unit, can }: { unit: string; can: Access }) {
  const refresh = useRefresh(unit);
  const [adding, setAdding] = useState(false);
  const [saved, setSaved] = useState<string>();
  return (
    <>
      <ReceiptsPanel
        unit={unit}
        can={can}
        gifts
        actions={
          can.contribute && (
            <Button variant="primary" onClick={() => setAdding(true)}>
              <PlusIcon aria-hidden />
              {m.fee_contribution_new()}
            </Button>
          )
        }
      />
      {adding && (
        <ContributionForm
          unit={unit}
          bank={can.bank}
          onClose={() => setAdding(false)}
          onSaved={(receipt) => {
            toast.success(m.fee_contribution_saved());
            setAdding(false);
            setSaved(receipt.id);
            refresh();
          }}
        />
      )}
      {saved && (
        <ReceiptSheet unit={unit} id={saved} can={can} onClose={() => setSaved(undefined)} />
      )}
    </>
  );
}

function ContributionForm({
  unit,
  bank,
  onSaved,
  onClose,
}: {
  unit: string;
  bank: boolean;
  onSaved: (receipt: FeeReceipt) => void;
  onClose: () => void;
}) {
  const [amount, setAmount] = useState(0);
  const [source, setSource] = useState(startSource);
  return (
    <FormDialog
      title={m.fee_contribution_new()}
      description={m.fee_contribution_note()}
      submit={m.fee_contribution_save()}
      onClose={onClose}
      onSaved={onSaved}
      send={async (key) => recordContribution(unit, key, { ...sourceBody(source), amount })}
    >
      {(errors, changed) => (
        <>
          <Field label={m.fee_contribution_amount()} error={errors.amount}>
            <RupiahInput name="amount" required value={amount} onValueChange={setAmount} />
          </Field>
          <MoneySource
            unit={unit}
            source={source}
            bank={bank}
            errors={errors}
            onChange={(patch) => {
              changed();
              setSource((now) => ({ ...now, ...patch }));
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
