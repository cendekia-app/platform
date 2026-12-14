import { createCollectiveDepositBodyLinesMax } from "@cendekia/contracts/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { Label } from "@cendekia/ui/components/label";
import { PlusIcon } from "@phosphor-icons/react";
import { useForm } from "@tanstack/react-form";
import { useRef } from "react";
import { toast } from "sonner";

import { useCollectiveDeposit } from "../hooks/use-collective-deposit";
import { type DepositForm as DepositValues, depositFormSchema, emptyLine } from "../model/deposit";

export function DepositForm() {
  const deposit = useCollectiveDeposit();
  const key = useRef(crypto.randomUUID());

  const form = useForm({
    defaultValues: { lines: [emptyLine] } satisfies DepositValues,
    validators: { onSubmit: depositFormSchema },
    onSubmit: async ({ value }) => {
      // On failure the query client shows the reason; the key stays, so a retry cannot record the deposit twice.
      const res = await deposit.mutateAsync({ form: value, key: key.current }).catch(() => null);
      if (!res) return;
      toast.success(m.deposit_saved({ count: res.count }), {
        description: formatRupiah(res.total),
      });
      key.current = crypto.randomUUID();
      form.reset();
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
                        onBlur={field.handleBlur}
                        onChange={(e) => field.handleChange(e.target.value)}
                        aria-invalid={field.state.meta.errors.length > 0}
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
      <form.Subscribe selector={(s) => s.isSubmitting}>
        {(submitting) => (
          <Button type="submit" variant="primary" loading={submitting} className="self-start">
            {m.deposit_submit()}
          </Button>
        )}
      </form.Subscribe>
    </form>
  );
}
