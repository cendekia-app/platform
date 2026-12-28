import {
  cancelInvoice,
  recordInvoicePayment,
  reverseInvoicePayment,
  type Invoice,
} from "@cendekia/api-client/billing";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog, text } from "~/components/form-dialog";
import { readOptions, writeOptions } from "~/lib/console-api";

import { integer } from "./common";

type Props = { invoice: Invoice; onClose: () => void };

/** Records a transfer that arrived; the amount starts at what is still due. */
export function RecordPayment({ invoice, onClose }: Props) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const left = invoice.total - invoice.paid;
  return (
    <FormDialog
      title={m.sub_inv_record()}
      description={m.sub_inv_record_hint({ left: formatRupiah(left) })}
      confirm={(form) =>
        m.sub_inv_record_ask({
          amount: formatRupiah(integer(form, "amount")),
          number: invoice.number,
          reference: text(form, "bankReference") ?? "",
        })
      }
      send={(form, key) =>
        recordInvoicePayment(
          invoice.id,
          {
            amount: integer(form, "amount"),
            receivedOn: text(form, "receivedOn") ?? "",
            bankReference: text(form, "bankReference") ?? "",
          },
          writeOptions(key),
        )
      }
      onClose={onClose}
    >
      {(errors) => (
        <>
          <Field label={m.sub_inv_amount()} error={errors.amount}>
            <Input
              name="amount"
              required
              inputMode="numeric"
              pattern="[1-9][0-9]{0,2}(\.?[0-9]{3})*|[1-9][0-9]*"
              defaultValue={left}
            />
          </Field>
          <Field label={m.prepaid_day()} error={errors.receivedOn}>
            <DatePicker name="receivedOn" required max={today} today={today} defaultValue={today} />
          </Field>
          <Field label={m.prepaid_reference()} error={errors.bankReference}>
            <Input
              name="bankReference"
              required
              minLength={3}
              maxLength={100}
              pattern="[A-Za-z0-9.\/_\-]+( [A-Za-z0-9.\/_\-]+)*"
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function ReasonSheet({
  title,
  description,
  send,
  onClose,
}: {
  title: string;
  description: string;
  send: (body: { reason: string }, key: string) => Promise<unknown>;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={title}
      description={description}
      submit={title}
      send={(form, key) => send({ reason: text(form, "reason") ?? "" }, key)}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={m.sub_inv_reason()} hint={m.sub_inv_reason_hint()} error={errors.reason}>
          <Textarea name="reason" required minLength={10} maxLength={500} />
        </Field>
      )}
    </FormDialog>
  );
}

export const CancelInvoice = ({ invoice, onClose }: Props) => (
  <ReasonSheet
    title={m.sub_inv_cancel()}
    description={m.sub_inv_cancel_hint({ number: invoice.number })}
    send={(body) => cancelInvoice(invoice.id, body, readOptions)}
    onClose={onClose}
  />
);

export const ReversePayment = ({
  invoice,
  payment,
  onClose,
}: Props & { payment: Invoice["payments"][number] }) => (
  <ReasonSheet
    title={m.sub_inv_reverse()}
    description={m.sub_inv_reverse_hint({
      amount: formatRupiah(payment.amount),
      reference: payment.bankReference,
    })}
    send={(body, key) => reverseInvoicePayment(invoice.id, payment.id, body, writeOptions(key))}
    onClose={onClose}
  />
);
