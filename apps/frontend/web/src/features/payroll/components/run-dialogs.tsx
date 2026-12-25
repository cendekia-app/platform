import type { PayRun } from "@cendekia/api-client/payroll";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { formText } from "~/lib/form-text";

import { payApi } from "../hooks/pay-api";
import { monthName } from "../model/words";

export type RunStep = "submit" | "approve" | "return" | "void" | "pay" | "rebuild";

/** The step somebody takes with a month, asked once more because everybody's pay depends on it. */
export function RunDialog({
  step,
  unit,
  run,
  onDone,
  onClose,
}: {
  step: RunStep;
  unit: string;
  run: PayRun;
  onDone: (run: PayRun, message: string) => void;
  onClose: () => void;
}) {
  const month = monthName(run.month);
  const about = m.pay_about({ month, count: run.people, amount: formatRupiah(run.net) });
  switch (step) {
    case "submit":
      return (
        <AskDialog
          title={m.pay_submit_title()}
          about={about}
          action={m.pay_submit()}
          send={() => payApi.submit(unit, run)}
          onDone={(next) => onDone(next, m.pay_submitted())}
          onClose={onClose}
        />
      );
    case "approve":
      return (
        <AskDialog
          title={m.pay_approve_title()}
          about={about}
          action={m.pay_approve()}
          send={() => payApi.decide(unit, run, "approved")}
          onDone={(next) => onDone(next, m.pay_approved())}
          onClose={onClose}
        />
      );
    case "rebuild":
      return (
        <AskDialog
          title={m.pay_rebuild_title()}
          about={m.pay_rebuild_about()}
          action={m.pay_rebuild()}
          send={() => payApi.rebuild(unit, run)}
          onDone={(next) => onDone(next, m.pay_rebuilt())}
          onClose={onClose}
        />
      );
    case "return":
      return (
        <ReasonDialog
          title={m.pay_return_title()}
          about={about}
          action={m.pay_return()}
          example={m.pay_return_example()}
          send={(note) => payApi.decide(unit, run, "returned", note)}
          onDone={(next) => onDone(next, m.pay_returned())}
          onClose={onClose}
        />
      );
    case "void":
      return (
        <ReasonDialog
          title={m.pay_void_title()}
          about={m.pay_void_about({ month })}
          action={m.pay_void()}
          example={m.pay_void_example()}
          send={(note) => payApi.decide(unit, run, "void", note)}
          onDone={(next) => onDone(next, m.pay_voided())}
          onClose={onClose}
        />
      );
    case "pay":
      return (
        <FormDialog
          title={m.pay_pay_title()}
          description={about}
          submit={m.pay_pay()}
          send={(_, form) => payApi.pay(unit, run, formText(form, "paidOn"))}
          onSaved={(next) => onDone(next, m.pay_paid())}
          onClose={onClose}
        >
          {(errors, changed) => (
            <Field label={m.pay_paid_on()} error={errors.paidOn}>
              <DatePicker name="paidOn" required onChange={changed} />
            </Field>
          )}
        </FormDialog>
      );
  }
}
