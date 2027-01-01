import type { CashDifference, CustodyAccount } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { CheckIcon } from "@phosphor-icons/react";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { DiscardDialog } from "~/components/desk/discard-dialog";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ignoreHeldEnter } from "~/lib/held-enter";

import { useCustodyChange } from "../hooks/use-custody";

type Close = { onClose: () => void };

const saved = (onClose: () => void) => () => {
  toast.success(m.cash_saved());
  onClose();
};

/** One cash form: it stays open while a result is unknown, so the same request can be sent again. */
function CashSheet({
  title,
  description,
  submit,
  write,
  dirty,
  onSubmit,
  onClose,
  children,
}: Close & {
  title: string;
  description: string;
  submit: string;
  write: ReturnType<typeof useCustodyChange>;
  dirty: boolean;
  onSubmit: (form: HTMLFormElement) => void;
  children: ReactNode;
}) {
  const [discarding, setDiscarding] = useState(false);
  const close = () => {
    if (write.busy) return;
    if (dirty) setDiscarding(true);
    else onClose();
  };
  return (
    <Dialog open onOpenChange={(open) => !open && close()}>
      <DialogContent>
        <form
          noValidate
          className="flex min-h-0 flex-1 flex-col"
          onKeyDownCapture={ignoreHeldEnter}
          onSubmit={(event) => {
            event.preventDefault();
            onSubmit(event.currentTarget);
          }}
        >
          <DialogHeader>
            <DialogTitle>{title}</DialogTitle>
            <DialogDescription>{description}</DialogDescription>
          </DialogHeader>
          <DialogBody>
            <fieldset disabled={write.busy} className="flex min-w-0 flex-col gap-4">
              {children}
            </fieldset>
            <CashWriteState write={write} />
          </DialogBody>
          <DialogFooter>
            <Button type="button" variant="ghost" disabled={write.busy} onClick={close}>
              {m.purpose_payment_cancel()}
            </Button>
            <Button
              type="submit"
              variant="primary"
              className="sm:ml-auto"
              disabled={!!write.retry}
              loading={write.busy && !write.retry}
            >
              <CheckIcon aria-hidden />
              {submit}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
      <DiscardDialog
        body={m.cash_discard()}
        open={discarding}
        onOpenChange={setDiscarding}
        onDiscard={onClose}
      />
    </Dialog>
  );
}

export function BankSheet({ unit, onClose }: Close & { unit: string }) {
  const [bank, setBank] = useState({ label: "", bankName: "", accountNumberLast4: "" });
  const { errors, check } = useFormCheck();
  const write = useCustodyChange(unit, saved(onClose));
  return (
    <CashSheet
      title={m.cash_bank_add()}
      description={m.cash_bank_desc()}
      submit={m.cash_bank_add()}
      write={write}
      dirty={Object.values(bank).some(Boolean)}
      onSubmit={(form) => check(form) && write.submit({ bank })}
      onClose={onClose}
    >
      <Field label={m.cash_label()} error={errors.label}>
        <Input
          name="label"
          required
          maxLength={60}
          value={bank.label}
          onChange={(event) => setBank({ ...bank, label: event.target.value })}
        />
      </Field>
      <Field label={m.cash_bank()} error={errors.bankName}>
        <Input
          name="bankName"
          required
          minLength={2}
          maxLength={60}
          value={bank.bankName}
          onChange={(event) => setBank({ ...bank, bankName: event.target.value })}
        />
      </Field>
      <Field label={m.cash_last()} error={errors.last}>
        <Input
          name="last"
          required
          maxLength={4}
          inputMode="numeric"
          pattern="[0-9]{4}"
          title={m.cash_digits()}
          value={bank.accountNumberLast4}
          onChange={(event) => setBank({ ...bank, accountNumberLast4: event.target.value })}
        />
      </Field>
    </CashSheet>
  );
}

const option = (account: CustodyAccount) => ({
  value: account.id,
  label: account.label,
  ...(account.balance !== undefined && { hint: formatRupiah(account.balance) }),
});

/** A withheld balance cannot refuse an amount here; the server still can. */
const exceeds = (source: CustodyAccount | undefined, amount: number) =>
  source?.balance !== undefined && amount > source.balance;

/** Money already moved between the safe and a bank account; both ends come from the active accounts. */
export function TransferSheet({
  unit,
  accounts,
  onClose,
}: Close & { unit: string; accounts: CustodyAccount[] }) {
  const [draft, setDraft] = useState({ from: "", to: "", amount: 0, reference: "" });
  const [tried, setTried] = useState(false);
  const { errors, check } = useFormCheck();
  const write = useCustodyChange(unit, saved(onClose));
  const source = accounts.find((account) => account.id === draft.from);
  const targets = accounts.filter((account) => source && account.kind !== source.kind);
  const over = exceeds(source, draft.amount);
  const amountError = over
    ? m.cash_most({ amount: formatRupiah(source?.balance ?? 0) })
    : tried && !draft.amount
      ? m.cash_need_amount()
      : undefined;
  return (
    <CashSheet
      title={m.cash_transfer()}
      description={m.cash_transfer_desc()}
      submit={m.cash_transfer()}
      write={write}
      dirty={!!draft.from || draft.amount > 0 || !!draft.reference}
      onSubmit={(form) => {
        setTried(true);
        if (!check(form) || !draft.from || !draft.to || !draft.amount || over) return;
        write.submit({
          transfer: {
            fromAccountId: draft.from,
            toAccountId: draft.to,
            amount: draft.amount,
            reference: draft.reference,
          },
        });
      }}
      onClose={onClose}
    >
      <Field label={m.cash_from()} error={tried && !draft.from && m.form_required()}>
        <Select
          disabled={write.busy}
          placeholder={m.cash_pick_account()}
          value={draft.from || undefined}
          options={accounts.map(option)}
          onValueChange={(from) => {
            // With one place left to put it, there is nothing to choose.
            const kind = accounts.find((account) => account.id === from)?.kind;
            const rest = accounts.filter((account) => account.kind !== kind);
            setDraft({ ...draft, from, to: rest.length === 1 ? (rest[0]?.id ?? "") : "" });
          }}
        />
      </Field>
      <Field label={m.cash_to()} error={tried && !draft.to && m.form_required()}>
        <Select
          disabled={write.busy || !source}
          placeholder={m.cash_pick_account()}
          value={draft.to || undefined}
          options={targets.map(option)}
          onValueChange={(to) => setDraft({ ...draft, to })}
        />
      </Field>
      <Field label={m.cash_amount()} error={amountError}>
        <RupiahInput
          value={draft.amount}
          onValueChange={(amount) => setDraft({ ...draft, amount })}
        />
      </Field>
      <Field label={m.cash_reference()} error={errors.reference}>
        <Input
          name="reference"
          required
          maxLength={40}
          value={draft.reference}
          onChange={(event) => setDraft({ ...draft, reference: event.target.value })}
        />
      </Field>
    </CashSheet>
  );
}

/** The row is the one that was opened, so a refresh that drops it never changes what is being paid. */
export function SettlementSheet({
  unit,
  shortage,
  onClose,
}: Close & { unit: string; shortage: CashDifference }) {
  const [amount, setAmount] = useState(0);
  const [tried, setTried] = useState(false);
  const write = useCustodyChange(unit, saved(onClose));
  const most = m.cash_most({ amount: formatRupiah(shortage.outstandingAmount) });
  const over = amount > shortage.outstandingAmount;
  return (
    <CashSheet
      title={shortage.holderName ?? m.cash_shortages()}
      description={m.cash_settle_desc()}
      submit={m.cash_settle()}
      write={write}
      dirty={amount > 0}
      onSubmit={() => {
        setTried(true);
        if (amount && !over) write.submit({ shortage, amount });
      }}
      onClose={onClose}
    >
      <Field
        label={m.cash_amount()}
        hint={over ? undefined : most}
        error={over ? most : tried && !amount && m.cash_need_amount()}
      >
        <RupiahInput value={amount} onValueChange={setAmount} />
      </Field>
    </CashSheet>
  );
}
