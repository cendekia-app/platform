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
import { useMutationState } from "@tanstack/react-query";
import { useEffect, useId, useRef, useSyncExternalStore } from "react";
import { toast } from "sonner";

import { collectiveDepositKey, useCollectiveDeposit } from "../hooks/use-collective-deposit";
import { useDemoOfflineDeposit } from "../hooks/use-demo-offline-deposit";
import { useDepositDefaults } from "../hooks/use-deposit-defaults";
import type { PendingDeposits } from "../hooks/use-pending-deposits";
import { useSavingsAccounts } from "../hooks/use-savings-accounts";
import { depositFormSchema, emptyLine, sameLines } from "../model/deposit";
import { isKnownRefusal } from "../model/deposit-outcome";
import type { OfflineDepositIntents, SavingsAccountOption } from "../model/savings-repository";

// At larger text sizes the form can be narrower than either action's single-line label.
const actionClass =
  "h-auto min-h-9 max-w-full self-start py-1.5 whitespace-normal [&>span]:min-w-0";

// Read the cache, not the current observer: the form may remount during a unit switch.
function useDepositSubmission(unit: string | null, heldKey: string | undefined) {
  const submissions = useMutationState({
    filters: { mutationKey: collectiveDepositKey, status: "pending" },
    select: (mutation) => mutation.state,
  });
  const paused =
    heldKey !== undefined &&
    submissions.some(
      ({ isPaused, variables }) =>
        isPaused &&
        typeof variables === "object" &&
        variables !== null &&
        "key" in variables &&
        variables.key === heldKey &&
        "unit" in variables &&
        variables.unit === unit,
    );

  // Any submission blocks a second send, but only its own unit displays the paused status.
  return { depositing: submissions.length > 0, paused };
}

/**
 * The collective deposit form for one unit. The page mounts one instance per unit, so a switch starts a fresh form.
 * Unconfirmed deposits live above the shell, so coming back to a unit shows its unconfirmed lines again, ready to
 * retry under the same key. When a deposit of the unit is confirmed, whichever form of the unit is on screen clears
 * its lines, also a form restored after the deposit was sent, so confirmed lines are never sent again under a new key.
 */
type DepositFormProps = {
  unit: string | null;
  pending: PendingDeposits;
  offline?: OfflineDepositIntents | null;
};

function useDepositForm({ unit, pending, offline }: DepositFormProps) {
  const { mutateAsync: sendDeposit } = useCollectiveDeposit();
  const accounts = useSavingsAccounts().data ?? [];
  const settled = useSyncExternalStore(pending.subscribe, () => pending.settled(unit));
  // A deposit whose outcome is not known yet locks the form on the lines sent under its key.
  const held = useSyncExternalStore(pending.subscribe, () => pending.of(unit));
  const demo = useDemoOfflineDeposit(offline, unit, pending, sendDeposit);
  const locked = held !== undefined || demo.locked;
  const { depositing, paused } = useDepositSubmission(unit, held?.key);

  const defaultValues = useDepositDefaults(pending, unit, settled, demo.queued?.form.lines);
  const form = useForm({
    defaultValues,
    validators: { onSubmit: depositFormSchema },
    onSubmit: async ({ value }) => {
      if (demo.handlesSubmit(value, held !== undefined)) return;
      // A pending deposit is resent exactly as first sent, under its key and to its unit; otherwise these lines get a
      // new key.
      const firstAttempt = pending.of(unit) === undefined;
      const sent = pending.send(unit, value.lines);
      // On failure the query client shows the reason. A known refusal recorded nothing, so it releases the key and
      // leaves the lines to correct; any other failure keeps the deposit locked to its key until it is resent.
      const res = await sendDeposit({
        form: { lines: sent.lines },
        key: sent.key,
        unit: sent.unit,
      }).catch((error: unknown) => {
        if (isKnownRefusal(error, { firstAttempt })) pending.release(sent.unit);
        return null;
      });
      if (!res) return;
      toast.success(m.deposit_saved({ count: res.count }), {
        description: formatRupiah(res.total),
      });
      // Settling clears this form, and any other form of the unit on screen holding the same lines (below).
      pending.settle(sent.unit);
    },
  });

  const restoredKey = demo.queued?.key;
  useEffect(() => {
    const queued = offline?.queued();
    if (
      queued?.key === restoredKey &&
      queued &&
      !sameLines(form.state.values.lines, queued.form.lines)
    )
      form.reset(queued.form);
  }, [offline, restoredKey, form]);

  // A confirmation since this form opened clears it when it still holds the confirmed lines, also after the person
  // touched them: sending them again would need a new key and record the deposit twice. Lines changed into another
  // deposit are kept. The form keeps its defaults through the reset, so a later render, which passes the same
  // defaults, never puts lines back that were corrected and then recorded.
  const seen = useRef(settled);
  useEffect(() => {
    if (!settled || settled === seen.current) return;
    seen.current = settled;
    if (sameLines(form.state.values.lines, settled.lines))
      form.reset({ lines: [emptyLine] }, { keepDefaultValues: true });
  }, [settled, form]);

  return { form, accounts, locked, paused, depositing, demo };
}

export function DepositForm(props: DepositFormProps) {
  const { form, accounts, locked, paused, depositing, demo } = useDepositForm(props);
  const accountList = useId();
  const firstAccount = useRef<HTMLInputElement>(null);
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        void form.handleSubmit();
      }}
    >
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
                      label={depositLabel("account", i, lines.state.value.length)}
                      error={
                        field.state.meta.errors.length > 0 ? m.deposit_account_invalid() : null
                      }
                    >
                      <Input
                        ref={i === 0 ? firstAccount : undefined}
                        value={field.state.value}
                        readOnly={locked}
                        onBlur={field.handleBlur}
                        onChange={(e) => {
                          if (!locked) field.handleChange(e.target.value);
                        }}
                        list={accounts.length > 0 ? accountList : undefined}
                      />
                    </Field>
                  )}
                </form.Field>
                <form.Field name={`lines[${i}].amount`}>
                  {(field) => (
                    <Field
                      htmlFor={field.name}
                      label={depositLabel("amount", i, lines.state.value.length)}
                      error={field.state.meta.errors.length ? amountError() : null}
                    >
                      <Input
                        inputMode="numeric"
                        data-numeric
                        value={field.state.value || ""}
                        readOnly={locked}
                        onBlur={field.handleBlur}
                        onChange={(e) => {
                          if (!locked)
                            field.handleChange(Number(e.target.value.replace(/\D/g, "")));
                        }}
                      />
                    </Field>
                  )}
                </form.Field>
              </div>
            ))}
            {!locked && lines.state.value.length < createCollectiveDepositBodyLinesMax && (
              <Button
                type="button"
                variant="ghost"
                className={`${actionClass} flex-wrap`}
                onClick={() => lines.pushValue(emptyLine)}
              >
                <PlusIcon aria-hidden />
                <span className="min-w-0 wrap-anywhere">{m.deposit_add_line()}</span>
              </Button>
            )}
          </div>
        )}
      </form.Field>
      <AccountOptions id={accountList} accounts={accounts} />
      {demo.cleanup && (
        <Button
          type="button"
          variant="secondary"
          className={actionClass}
          onClick={() => {
            const discarded = demo.cleanup?.run();
            if (!discarded) return;
            if (
              discarded.kind === "orphaned" ||
              sameLines(form.state.values.lines, discarded.intent.form.lines)
            )
              form.reset({ lines: [emptyLine] }, { keepDefaultValues: true });
            firstAccount.current?.focus();
          }}
        >
          <span className="min-w-0 wrap-anywhere">{demo.cleanup.label}</span>
        </Button>
      )}
      <form.Subscribe selector={(s) => s.isSubmitting}>
        {(submitting) => (
          <SubmitRow
            paused={paused}
            unknown={locked && !depositing && !demo.locked}
            offlineNotice={demo.notice}
            submitting={submitting}
            disabled={depositing || demo.disabled}
          />
        )}
      </form.Subscribe>
    </form>
  );
}

function depositLabel(field: "account" | "amount", index: number, count: number) {
  if (count === 1) return field === "account" ? m.deposit_account() : m.deposit_amount();

  const row = index + 1;
  return field === "account" ? m.deposit_account_row({ row }) : m.deposit_amount_row({ row });
}

function amountError() {
  return m.deposit_amount_invalid({
    minimum: formatRupiah(createCollectiveDepositBodyLinesItemAmountMin),
    maximum: formatRupiah(createCollectiveDepositBodyLinesItemAmountMax),
  });
}

/** The browser suggests the unit's accounts by student, so nobody types an account ID. */
function AccountOptions({
  id,
  accounts,
}: {
  id: string;
  accounts: readonly SavingsAccountOption[];
}) {
  return (
    <datalist id={id}>
      {accounts.map((a) => (
        <option key={a.id} value={a.id}>
          {m.deposit_account_option({ name: a.studentName, classGroup: a.classGroup, nis: a.nis })}
        </option>
      ))}
    </datalist>
  );
}

/**
 * The submit button. While a deposit's outcome is unknown it resends that deposit, and a note says why the lines are
 * locked and that resending never records it twice.
 */
function SubmitRow(props: {
  paused: boolean;
  unknown: boolean;
  offlineNotice: string;
  submitting: boolean;
  disabled: boolean;
}) {
  const { paused, unknown, offlineNotice, submitting, disabled } = props;
  const notice =
    offlineNotice || (paused ? m.deposit_paused() : unknown ? m.deposit_unknown() : "");
  return (
    <>
      <output className="text-sm text-muted-foreground empty:absolute">{notice}</output>
      <Button
        type="submit"
        variant="primary"
        loading={submitting && !paused}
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
