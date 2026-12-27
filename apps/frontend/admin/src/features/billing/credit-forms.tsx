import {
  createCreditAdjustment,
  createTopUp,
  rejectTopUpRequest,
  verifyTopUpRequest,
  type ConsoleTopUpRequest,
} from "@cendekia/api-client/billing";
import {
  CreateCreditAdjustmentBody,
  RejectTopUpRequestBody,
  VerifyTopUpRequestBody,
} from "@cendekia/contracts/billing";
import { formatDate, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ConfirmedForm } from "@cendekia/ui/components/confirmed-form";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { writeOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";

import { field, integer, useDecision } from "./common";

type TransferProps = { foundation: string; row?: ConsoleTopUpRequest };
export function Transfer({ foundation, row }: TransferProps) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const { nameOf } = useDirectory();
  return (
    <ConfirmedForm
      {...useDecision()}
      label={row ? m.prepaid_verify() : m.prepaid_direct()}
      prepare={(form) => {
        const parsed = VerifyTopUpRequestBody.safeParse({
          receivedAmount: integer(form, "receivedAmount"),
          bankReference: field(form, "bankReference"),
          receivedOn: field(form, "receivedOn"),
        });
        if (!parsed.success || parsed.data.receivedOn > today) return null;
        const body = parsed.data;
        return {
          summary: (
            <p>
              {nameOf(foundation)} · {row?.reference} {formatRupiah(body.receivedAmount)} ·{" "}
              {body.bankReference} · {formatDate(new Date(body.receivedOn))}
            </p>
          ),
          submit: async (key) => {
            if (row) await verifyTopUpRequest(row.id, body, writeOptions(key));
            else await createTopUp(foundation, body, writeOptions(key));
          },
        };
      }}
    >
      <Field label={m.prepaid_received()}>
        <Input required inputMode="numeric" name="receivedAmount" />
      </Field>
      <Field label={m.prepaid_reference()}>
        <Input required name="bankReference" />
      </Field>
      <Field label={m.prepaid_day()}>
        <DatePicker required name="receivedOn" max={today} today={today} />
      </Field>
    </ConfirmedForm>
  );
}
export function Reason({ foundation, row }: TransferProps) {
  const { nameOf } = useDirectory();
  return (
    <ConfirmedForm
      {...useDecision()}
      label={row ? m.prepaid_reject() : m.prepaid_adjustment()}
      prepare={(form) => {
        const reason = field(form, "reason");
        if (row) {
          if (!RejectTopUpRequestBody.safeParse({ reason }).success) return null;
          return {
            summary: (
              <p>
                {row.reference} · {reason}
              </p>
            ),
            submit: async (key) => {
              await rejectTopUpRequest(row.id, { reason }, writeOptions(key));
            },
          };
        }
        const parsed = CreateCreditAdjustmentBody.safeParse({
          amount: integer(form, "amount"),
          reason,
        });
        if (!parsed.success) return null;
        return {
          summary: (
            <p>
              {nameOf(foundation)} · {formatRupiah(parsed.data.amount)} · {reason}
            </p>
          ),
          submit: async (key) => {
            await createCreditAdjustment(foundation, parsed.data, writeOptions(key));
          },
        };
      }}
    >
      {!row && (
        <Field label={m.prepaid_adjust()}>
          <Input required name="amount" />
        </Field>
      )}
      <Field label={m.prepaid_reason()}>
        <Input required name="reason" minLength={10} maxLength={500} />
      </Field>
    </ConfirmedForm>
  );
}
