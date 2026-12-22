import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import {
  createCollectiveDepositBodyLinesItemAmountMax,
  createCollectiveDepositBodyLinesItemAmountMin,
  createCollectiveDepositBodyLinesMax,
} from "@cendekia/contracts/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { PlusIcon } from "@phosphor-icons/react";
import { useForm } from "@tanstack/react-form";
import { useIsMutating } from "@tanstack/react-query";
import { useEffect, useId, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { toast } from "sonner";

import { collectiveDepositKey, useCollectiveDeposit } from "../hooks/use-collective-deposit";
import { useDepositDefaults } from "../hooks/use-deposit-defaults";
import type { PendingDeposits } from "../hooks/use-pending-deposits";
import { type AccountChoice, accountChoices } from "../model/account-options";
import { type DepositForm, depositFormSchema, emptyLine, sameLines } from "../model/deposit";
import { isKnownRefusal } from "../model/deposit-outcome";
import { depositProblemOf, type DepositProblem } from "../model/deposit-problem";
import { captureIdentity } from "../model/deposit-receipt";
import type { SavingsAccountOption } from "../model/savings-repository";
import { DepositReceipt } from "./deposit-receipt";

// At larger text sizes the form can be narrower than either action's single-line label.
const actionClass =
  "h-auto min-h-9 max-w-full self-start py-1.5 whitespace-normal [&>span]:min-w-0";

type DepositSend = { form: DepositForm; key: string; unit: string | null };

/**
 * Sends the unit's deposit and settles it. A pending deposit is resent exactly as first sent, under its key, unit and
 * class; otherwise these lines get a new key. A known refusal recorded nothing, so it releases the key and leaves the
 * lines to correct (and rethrows for the form to describe); any other failure keeps the deposit locked to its key.
 */
async function sendDeposit(
  input: {
    pending: PendingDeposits;
    unit: string | null;
    classGroupId: string | null;
    lines: DepositForm["lines"];
    /** The class name and students as they are now; a first attempt keeps them with its key for every resend. */
    className: string | null;
    accounts: readonly SavingsAccountOption[];
  },
  mutate: (args: DepositSend) => Promise<CollectiveDeposit>,
) {
  const { pending, unit } = input;
  const firstAttempt = pending.of(unit) === undefined;
  const sent = pending.send(
    unit,
    input.lines,
    input.classGroupId,
    captureIdentity(
      input.className,
      input.accounts,
      input.lines.map((l) => l.accountId),
    ),
  );
  let res: CollectiveDeposit;
  try {
    res = await mutate({
      form: { lines: sent.lines, ...(sent.classGroupId && { classGroupId: sent.classGroupId }) },
      key: sent.key,
      unit: sent.unit,
    });
  } catch (error) {
    if (isKnownRefusal(error, { firstAttempt })) pending.release(sent.unit);
    throw error;
  }
  toast.success(m.deposit_saved({ count: res.count }), { description: formatRupiah(res.total) });
  // The receipt is kept above the form, for the unit and class the deposit went to, so a switch while it was in
  // flight never loses it. Settling then clears this form, and any other form of the unit holding the same lines.
  pending.record(sent.unit, sent.classGroupId, res, sent.identity);
  pending.settle(sent.unit);
  return res;
}

/**
 * A confirmation since this form opened clears it when it still holds the confirmed lines, also after the person
 * touched them: sending them again would need a new key and record the deposit twice. Lines changed into another
 * deposit are kept. The form keeps its defaults through the reset, so a later render, which passes the same
 * defaults, never puts lines back that were corrected and then recorded.
 */
function useClearOnSettled(
  form: {
    state: { values: DepositForm };
    reset: (values: DepositForm, options: { keepDefaultValues: boolean }) => void;
  },
  settled: ReturnType<PendingDeposits["settled"]>,
) {
  const seen = useRef(settled);
  useEffect(() => {
    if (!settled || settled === seen.current) return;
    seen.current = settled;
    if (sameLines(form.state.values.lines, settled.lines))
      form.reset({ lines: [emptyLine] }, { keepDefaultValues: true });
  }, [settled, form]);
}

/**
 * The collective deposit form for one unit. The page mounts one instance per unit, so a switch starts a fresh form.
 * Unconfirmed deposits live above the shell, so coming back to a unit shows its unconfirmed lines again, ready to
 * retry under the same key. When a deposit of the unit is confirmed, whichever form of the unit is on screen clears
 * its lines, also a form restored after the deposit was sent, so confirmed lines are never sent again under a new key.
 */
type DepositProps = {
  unit: string | null;
  pending: PendingDeposits;
  /** The class chosen in the header; sent with a first attempt, and a resend keeps the class it was made for. */
  classGroupId?: string | null;
  /** The name of that class, kept on the receipt so a later switch never changes it. */
  className?: string | null;
  /** The students to pick from: the class chosen in the header, or the unit's accounts. */
  accounts: readonly SavingsAccountOption[];
};

function useDepositForm({
  unit,
  pending,
  classGroupId = null,
  className = null,
  accounts,
}: DepositProps) {
  const deposit = useCollectiveDeposit();
  // Any collective deposit in flight, also one sent from the previous unit's form, blocks a second submission.
  const depositing = useIsMutating({ mutationKey: collectiveDepositKey }) > 0;
  const choices = useMemo(() => accountChoices(accounts), [accounts]);
  const accountList = useId();
  const settled = useSyncExternalStore(pending.subscribe, () => pending.settled(unit));
  // A deposit whose outcome is not known yet locks the form on the lines sent under its key.
  const held = useSyncExternalStore(pending.subscribe, () => pending.of(unit));
  const locked = held !== undefined;
  const [problem, setProblem] = useState<DepositProblem | null>(null);

  const [invalid, setInvalid] = useState<Record<number, string>>({});
  const defaultValues = useDepositDefaults(pending, unit, settled);
  const form = useForm({
    defaultValues,
    validators: { onSubmit: depositFormSchema },
    onSubmit: async ({ value }) => {
      setProblem(null);
      pending.dismiss(unit, classGroupId);
      await sendDeposit(
        { pending, unit, classGroupId, className, accounts, lines: value.lines },
        (args) => deposit.mutateAsync(args),
      ).catch((error: unknown) => {
        setProblem(depositProblemOf(error));
      });
    },
  });

  useClearOnSettled(form, settled);

  return { form, problem, invalid, setInvalid, choices, accountList, locked, depositing, settled };
}

export function DepositForm(props: DepositProps) {
  const { pending, unit, classGroupId = null } = props;
  const { form, problem, invalid, setInvalid, choices, accountList, locked, depositing, settled } =
    useDepositForm(props);
  const focusRow = useRef<number | null>(null);
  useEffect(() => {
    if (locked) focusRow.current = null;
  }, [locked]);
  useEffect(() => {
    if (settled) focusRow.current = null;
  }, [settled]);
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        void form.handleSubmit();
      }}
    >
      <RecordedReceipt pending={pending} unit={unit} classGroupId={classGroupId} />
      <form.Field name="lines" mode="array">
        {(lines) => (
          <div className="flex flex-col gap-3">
            {lines.state.value.map((_, i) => (
              // Form rows have no stable ID until they are saved.
              // oxlint-disable-next-line react/no-array-index-key
              <div key={i} className="grid gap-3 sm:grid-cols-[1fr_180px]">
                <form.Field name={`lines[${i}].accountId`}>
                  {(field) => (
                    <Field
                      htmlFor={field.name}
                      label={
                        lines.state.value.length === 1
                          ? m.deposit_account()
                          : m.deposit_row({ field: m.deposit_account(), row: i + 1 })
                      }
                      error={
                        field.state.meta.errors.length > 0
                          ? m.deposit_account_invalid()
                          : (problem?.lines.get(i) ?? null)
                      }
                    >
                      <StudentInput
                        inputRef={(node) => {
                          if (node && !locked && !node.readOnly && focusRow.current === i) {
                            focusRow.current = null;
                            node.focus();
                          }
                        }}
                        value={field.state.value}
                        choices={choices}
                        readOnly={locked}
                        list={choices.length > 0 ? accountList : undefined}
                        onBlur={field.handleBlur}
                        onChange={field.handleChange}
                      />
                    </Field>
                  )}
                </form.Field>
                <form.Field name={`lines[${i}].amount`}>
                  {(field) => (
                    <Field
                      htmlFor={field.name}
                      label={
                        lines.state.value.length === 1
                          ? m.deposit_amount()
                          : m.deposit_row({ field: m.deposit_amount(), row: i + 1 })
                      }
                      error={invalid[i] || field.state.meta.errors.length ? amountError() : null}
                    >
                      <Input
                        inputMode="numeric"
                        data-numeric
                        value={invalid[i] ?? (field.state.value || "")}
                        readOnly={locked}
                        onBlur={field.handleBlur}
                        onChange={(e) => {
                          if (locked) return;
                          const raw = e.target.value;
                          const value = parseAmount(raw);
                          const accepted = value > 0;
                          setInvalid((current) => {
                            const next = { ...current };
                            if (accepted || !raw) delete next[i];
                            else next[i] = raw;
                            return next;
                          });
                          field.handleChange(accepted ? value : 0);
                        }}
                      />
                    </Field>
                  )}
                </form.Field>
              </div>
            ))}
            {!locked && lines.state.value.length < createCollectiveDepositBodyLinesMax && (
              <AddLineButton
                onAdd={() => {
                  if (locked || lines.state.value.length >= createCollectiveDepositBodyLinesMax)
                    return;
                  focusRow.current = lines.state.value.length;
                  lines.pushValue(emptyLine);
                }}
              />
            )}
          </div>
        )}
      </form.Field>
      {problem?.summary && (
        <p role="alert" className="text-sm text-destructive-ink">
          {problem.summary}
        </p>
      )}
      <AccountOptions id={accountList} choices={choices} />
      <form.Subscribe selector={(s) => s.isSubmitting}>
        {(submitting) => (
          <SubmitRow
            unknown={locked && !depositing}
            submitting={submitting}
            disabled={depositing}
          />
        )}
      </form.Subscribe>
    </form>
  );
}

/** The receipt the server gave for this unit and class, kept above the form so a switch in flight never loses it. */
function RecordedReceipt(props: {
  pending: PendingDeposits;
  unit: string | null;
  classGroupId: string | null;
}) {
  const { pending, unit, classGroupId } = props;
  const receipt = useSyncExternalStore(pending.subscribe, () =>
    pending.recorded(unit, classGroupId),
  );
  if (!receipt) return null;
  return (
    <DepositReceipt
      deposit={receipt.deposit}
      identity={receipt.identity}
      onDismiss={() => pending.dismiss(unit, classGroupId)}
    />
  );
}

function AddLineButton({ onAdd }: { onAdd: () => void }) {
  return (
    <Button type="button" variant="ghost" className={`${actionClass} flex-wrap`} onClick={onAdd}>
      <PlusIcon aria-hidden />
      <span className="min-w-0 wrap-anywhere">{m.deposit_add_line()}</span>
    </Button>
  );
}

export function parseAmount(raw: string) {
  if (!/^(?:Rp *)?(?:[0-9]+|[0-9]{1,3}(?:\.[0-9]{3})+)$/u.test(raw)) return 0;
  const value = Number(raw.replace(/^Rp */u, "").replaceAll(".", ""));
  return Number.isSafeInteger(value) &&
    value >= createCollectiveDepositBodyLinesItemAmountMin &&
    value <= createCollectiveDepositBodyLinesItemAmountMax
    ? value
    : 0;
}

export function amountError() {
  return m.deposit_amount_invalid({
    minimum: formatRupiah(createCollectiveDepositBodyLinesItemAmountMin),
    maximum: formatRupiah(createCollectiveDepositBodyLinesItemAmountMax),
  });
}

/** The student field: shows a picked student by name while the form keeps the account behind it. */
function StudentInput(props: {
  inputRef?: (node: HTMLInputElement | null) => void;
  value: string;
  choices: readonly AccountChoice[];
  readOnly: boolean;
  list: string | undefined;
  onBlur: () => void;
  onChange: (accountId: string) => void;
}) {
  const { inputRef, value, choices, readOnly, list, onBlur, onChange } = props;
  return (
    <Input
      ref={inputRef}
      value={choices.find((c) => c.id === value)?.label ?? value}
      readOnly={readOnly}
      autoComplete="off"
      list={list}
      onBlur={onBlur}
      onChange={(e) => {
        if (!readOnly)
          onChange(choices.find((c) => c.label === e.target.value)?.id ?? e.target.value);
      }}
    />
  );
}

/** The browser suggests the class's students by name, so nobody types an account ID. */
function AccountOptions({ id, choices }: { id: string; choices: readonly AccountChoice[] }) {
  return (
    <datalist id={id}>
      {choices.map((c) => (
        <option key={c.id} value={c.label} aria-label={c.label} />
      ))}
    </datalist>
  );
}

/**
 * The submit button. While a deposit's outcome is unknown it resends that deposit, and a note says why the lines are
 * locked and that resending never records it twice.
 */
function SubmitRow(props: { unknown: boolean; submitting: boolean; disabled: boolean }) {
  const { unknown, submitting, disabled } = props;
  return (
    <>
      {unknown && <output className="text-sm text-muted-foreground">{m.deposit_unknown()}</output>}
      <Button
        type="submit"
        variant="primary"
        loading={submitting}
        disabled={disabled}
        className={actionClass}
      >
        <span className="min-w-0 wrap-anywhere">
          {unknown ? m.deposit_resend() : m.deposit_submit()}
        </span>
      </Button>
    </>
  );
}
