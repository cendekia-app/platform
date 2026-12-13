import { createCollectiveDepositBodyLinesMax } from "@cendekia/contracts/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { Label } from "@cendekia/ui/components/label";
import { PlusIcon } from "@phosphor-icons/react";
import { useForm } from "@tanstack/react-form";
import { useIsMutating } from "@tanstack/react-query";
import { useEffect, useId, useRef, useSyncExternalStore } from "react";
import { toast } from "sonner";

import { collectiveDepositKey, useCollectiveDeposit } from "../hooks/use-collective-deposit";
import type { PendingDeposits } from "../hooks/use-pending-deposits";
import { useSavingsAccounts } from "../hooks/use-savings-accounts";
import {
  type DepositForm as DepositValues,
  depositFormSchema,
  emptyLine,
  sameLines,
} from "../model/deposit";

/**
 * The collective deposit form for one unit. The page mounts one instance per unit, so a switch starts a fresh form.
 * Unconfirmed deposits live above the shell, so coming back to a unit shows its unconfirmed lines again, ready to
 * retry under the same key. When a deposit of the unit is confirmed, whichever form of the unit is on screen clears
 * its lines, also a form restored after the deposit was sent, so confirmed lines are never sent again under a new key.
 */
export function DepositForm({ unit, pending }: { unit: string; pending: PendingDeposits }) {
  const deposit = useCollectiveDeposit();
  // Any collective deposit in flight, also one sent from the previous unit's form, blocks a second submission.
  const depositing = useIsMutating({ mutationKey: collectiveDepositKey }) > 0;
  const accounts = useSavingsAccounts().data ?? [];
  const accountList = useId();
  const settled = useSyncExternalStore(pending.subscribe, () => pending.settled(unit));

  const form = useForm({
    defaultValues: { lines: pending.of(unit)?.lines ?? [emptyLine] } satisfies DepositValues,
    validators: { onSubmit: depositFormSchema },
    onSubmit: async ({ value }) => {
      // On failure the query client shows the reason; the deposit stays pending, so a retry reuses its key.
      const res = await deposit
        .mutateAsync({ form: value, key: pending.send(unit, value.lines) })
        .catch(() => null);
      if (!res) return;
      toast.success(m.deposit_saved({ count: res.count }), {
        description: formatRupiah(res.total),
      });
      // Settling clears this form, and any other form of the unit on screen holding the same lines (below).
      pending.settle(unit);
    },
  });

  // A confirmation since this form opened clears it when it still holds the confirmed lines, also after the person
  // touched them: sending them again would need a new key and record the deposit twice. Lines changed into another
  // deposit are kept.
  const seen = useRef(settled);
  useEffect(() => {
    if (!settled || settled === seen.current) return;
    seen.current = settled;
    if (sameLines(form.state.values.lines, settled.lines)) form.reset({ lines: [emptyLine] });
  }, [settled, form]);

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
            {lines.state.value.length < createCollectiveDepositBodyLinesMax && (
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
        {(submitting) => (
          <Button
            type="submit"
            variant="primary"
            loading={submitting}
            disabled={depositing}
            className="self-start"
          >
            {m.deposit_submit()}
          </Button>
        )}
      </form.Subscribe>
    </form>
  );
}
