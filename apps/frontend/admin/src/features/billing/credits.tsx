import {
  createCreditAdjustment,
  createTopUp,
  getConsoleCreditBalance,
  listConsoleCreditEntries,
  listConsoleTopUpRequests,
  rejectTopUpRequest,
  verifyTopUpRequest,
  type ConsoleTopUpRequest,
} from "@cendekia/api-client/billing";
import {
  CreateCreditAdjustmentBody,
  RejectTopUpRequestBody,
  VerifyTopUpRequestBody,
} from "@cendekia/contracts/billing";
import { formatDateTime, formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ConfirmedForm } from "@cendekia/ui/components/confirmed-form";
import { CreditHistory, ReadState, WalletBalance } from "@cendekia/ui/components/credit-wallet";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { consoleError, readOptions, writeOptions } from "../activation/hooks/console-api";
import { BillingPage, field, integer, Records, useDecision } from "./common";

type TransferProps = { foundation: string; row?: ConsoleTopUpRequest; onBack?: () => void };
function Transfer({ foundation, row, onBack }: TransferProps) {
  const [today] = useState(() => formatIsoDate(new Date()));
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
              {foundation} · {row?.reference} {formatRupiah(body.receivedAmount)} ·{" "}
              {body.bankReference} · {body.receivedOn}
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
      {onBack && (
        <Button type="button" variant="secondary" className="w-fit" onClick={onBack}>
          {m.prepaid_back()}
        </Button>
      )}
    </ConfirmedForm>
  );
}
function Reason({ foundation, row, onBack }: TransferProps) {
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
              {foundation} · {formatRupiah(parsed.data.amount)} · {reason}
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
      {onBack && (
        <Button type="button" variant="secondary" className="w-fit" onClick={onBack}>
          {m.prepaid_back()}
        </Button>
      )}
    </ConfirmedForm>
  );
}
async function queue(cursor?: string) {
  const result = await listConsoleTopUpRequests({ cursor, status: "pending" }, readOptions);
  if (result.status !== 200) throw new Error();
  return result.data;
}
function Pending({ row, select }: { row: ConsoleTopUpRequest; select: (id: string) => void }) {
  const [now] = useState(() => Date.now());
  const days = Math.max(0, Math.floor((now - Date.parse(row.requestedAt)) / 86400000));
  const [action, setAction] = useState<"verify" | "reject">();
  return (
    <li className="grid gap-3 py-4">
      <strong>
        {row.reference} · {formatRupiah(row.amount)}
      </strong>
      <p>
        {formatDateTime(new Date(row.requestedAt))} · {m.prepaid_age({ days: formatNumber(days) })}
      </p>
      <button
        type="button"
        className="w-fit text-start text-primary underline"
        onClick={() => select(row.foundationId)}
      >
        {m.prepaid_foundation()} · {row.foundationId}
      </button>
      {action === "verify" ? (
        <Transfer foundation={row.foundationId} row={row} onBack={() => setAction(undefined)} />
      ) : action === "reject" ? (
        <Reason foundation={row.foundationId} row={row} onBack={() => setAction(undefined)} />
      ) : (
        <div className="flex flex-wrap gap-2">
          <Button onClick={() => setAction("verify")}>{m.prepaid_verify()}</Button>
          <Button variant="danger" onClick={() => setAction("reject")}>
            {m.prepaid_reject()}
          </Button>
        </div>
      )}
    </li>
  );
}
function Foundation({ id }: { id: string }) {
  const balance = useQuery({
    queryKey: ["billing", "balance", id],
    queryFn: async () => {
      const response = await getConsoleCreditBalance(id, readOptions);
      if (response.status !== 200) throw new Error();
      return response.data;
    },
  });
  if (!balance.isSuccess)
    return (
      <ReadState retry={() => void balance.refetch()} failed={balance.isError}>
        {consoleError(balance.error)}
      </ReadState>
    );
  return (
    <>
      <h2 className="font-semibold">
        {m.prepaid_foundation()} · {id}
      </h2>
      <WalletBalance balance={balance.data} />
      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader title={m.prepaid_direct()} />
          <CardBody>
            <Transfer foundation={id} />
          </CardBody>
        </Card>
        <Card>
          <CardHeader title={m.prepaid_adjustment()} />
          <CardBody>
            <Reason foundation={id} />
          </CardBody>
        </Card>
      </div>
      <Card>
        <CardHeader title={m.prepaid_history()} />
        <CardBody>
          <Records
            scope={"entries-" + id}
            load={async (cursor) => {
              const response = await listConsoleCreditEntries(id, { cursor }, readOptions);
              if (response.status !== 200) throw new Error();
              return response.data;
            }}
          >
            {(items) => <CreditHistory items={items} />}
          </Records>
        </CardBody>
      </Card>
    </>
  );
}
export function ConsoleCredits() {
  const [foundation, setFoundation] = useState("");
  return (
    <BillingPage title={m.prepaid_credits()}>
      <Card>
        <CardHeader title={m.prepaid_queue()} />
        <CardBody>
          <Records scope="pending" load={queue}>
            {(items) => (
              <ul className="divide-y">
                {items.map((row) => (
                  <Pending key={row.id} row={row} select={setFoundation} />
                ))}
              </ul>
            )}
          </Records>
        </CardBody>
      </Card>
      <form
        className="flex flex-wrap items-end gap-3"
        onSubmit={(event) => {
          event.preventDefault();
          setFoundation(field(new FormData(event.currentTarget), "foundation"));
        }}
      >
        <Field className="min-w-0 grow" label={m.prepaid_foundation()}>
          <Input
            name="foundation"
            required
            pattern="[a-fA-F0-9]{8}(-[a-fA-F0-9]{4}){3}-[a-fA-F0-9]{12}"
          />
        </Field>
        <Button type="submit">{m.prepaid_show()}</Button>
      </form>
      {foundation && <Foundation key={foundation} id={foundation} />}
    </BillingPage>
  );
}
