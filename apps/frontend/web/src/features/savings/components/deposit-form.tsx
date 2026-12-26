import { createCollectiveDepositBodyLinesMax } from "@cendekia/contracts/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { Label } from "@cendekia/ui/components/label";
import { PlusIcon } from "@phosphor-icons/react";
import { useForm } from "@tanstack/react-form";
import { useIsMutating } from "@tanstack/react-query";
import { useId } from "react";
import { toast } from "sonner";

import { collectiveDepositKey, useCollectiveDeposit } from "../hooks/use-collective-deposit";
import type { PendingDeposits } from "../hooks/use-pending-deposits";
import { useSavingsAccounts } from "../hooks/use-savings-accounts";
import { type DepositForm as DepositValues, depositFormSchema, emptyLine } from "../model/deposit";
import { wasRefused } from "../model/deposit-outcome";

/**
 * The collective deposit form for one unit. The page mounts one instance per unit and confirmed deposit, so a switch
 * starts a fresh form and a confirmation clears the unit's form wherever it is shown. Unconfirmed deposits live in
 * the page. While a unit's deposit is unconfirmed its lines are locked and the only action is to send them
 * again under the same key; a refusal before any attempt went unanswered means nothing was recorded, so the lines
 * unlock for correction.
 */
export function DepositForm({ unit, pending }: { unit: string; pending: PendingDeposits }) {
  const deposit = useCollectiveDeposit();
  // Any collective deposit in flight, also one sent from the previous unit's form, blocks a second submission.
  const depositing = useIsMutating({ mutationKey: collectiveDepositKey }) > 0;
  const accounts = useSavingsAccounts().data ?? [];
  const accountList = useId();
  const unconfirmed = pending.of(unit) !== undefined;

  const form = useForm({
    defaultValues: { lines: pending.of(unit)?.lines ?? [emptyLine] } satisfies DepositValues,
    validators: { onSubmit: depositFormSchema },
    onSubmit: async ({ value }) => {
      const attempt = pending.begin(unit, value.lines);
      // On failure the query client shows the reason. Without an answer the deposit may be recorded, so it stays
      // pending; a refusal of a deposit that was never left unanswered recorded nothing, so its lines unlock.
      const res = await deposit
        .mutateAsync({ form: { lines: attempt.lines }, key: attempt.key })
        .catch((error: unknown) => {
          pending.fail(unit, wasRefused(error));
          return null;
        });
      if (!res) return;
      toast.success(m.deposit_saved({ count: res.count }), {
        description: formatRupiah(res.total),
      });
      // The page remounts the unit's form on confirmation, so whichever instance shows the unit starts empty.
      pending.settle(unit);
    },
  });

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
                    <div className="flex flex-col gap-1.5">
                      <Label htmlFor={field.name}>{m.deposit_account()}</Label>
                      <Input
                        id={field.name}
                        value={field.state.value}
                        readOnly={unconfirmed}
                        onBlur={field.handleBlur}
                        onChange={(e) => field.handleChange(e.target.value)}
                        aria-invalid={field.state.meta.errors.length > 0}
                        list={accounts.length > 0 ? accountList : undefined}
                      />
                    </div>
                  )}
                </form.Field>
                <form.Field name={`lines[${i}].amount`}>
                  {(field) => (
                    <div className="flex flex-col gap-1.5">
                      <Label htmlFor={field.name}>{m.deposit_amount()}</Label>
                      <Input
                        id={field.name}
                        inputMode="numeric"
                        data-numeric
                        value={field.state.value || ""}
                        readOnly={unconfirmed}
                        onBlur={field.handleBlur}
                        onChange={(e) =>
                          field.handleChange(Number(e.target.value.replace(/\D/g, "")))
                        }
                        aria-invalid={field.state.meta.errors.length > 0}
                      />
                    </div>
                  )}
                </form.Field>
              </div>
            ))}
            {!unconfirmed && lines.state.value.length < createCollectiveDepositBodyLinesMax && (
              <Button
                type="button"
                variant="ghost"
                className="self-start"
                onClick={() => lines.pushValue(emptyLine)}
              >
                <PlusIcon aria-hidden />
                {m.deposit_add_line()}
              </Button>
            )}
          </div>
        )}
      </form.Field>
      {/* The browser suggests the unit's accounts by student, so nobody types an account ID. */}
      <datalist id={accountList}>
        {accounts.map((a) => (
          <option key={a.id} value={a.id}>
            {m.deposit_account_option({
              name: a.studentName,
              classGroup: a.classGroup,
              nis: a.nis,
            })}
          </option>
        ))}
      </datalist>
      <form.Subscribe selector={(s) => s.isSubmitting}>
        {(submitting) => {
          const sending = submitting || depositing;
          // Once an attempt ends without an answer, the only way on is to send the same lines again.
          const retry = unconfirmed && !sending;
          return (
            <>
              {retry && <p className="text-sm text-muted-foreground">{m.deposit_unconfirmed()}</p>}
              <Button
                type="submit"
                variant="primary"
                loading={sending}
                disabled={sending}
                className="self-start"
              >
                {retry ? m.deposit_retry() : m.deposit_submit()}
              </Button>
            </>
          );
        }}
      </form.Subscribe>
    </form>
  );
}
