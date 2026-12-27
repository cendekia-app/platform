import type { CustodyAccount, DuePayout, Payout } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { DetailHeader } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tag } from "@cendekia/ui/components/tag";
import { PrinterIcon, ShieldCheckIcon } from "@phosphor-icons/react";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useMemo, useState } from "react";

import { errorMessage } from "~/api/errors";
import { Money } from "~/components/dashboard/money";
import { GuardianPinDialog } from "~/components/desk/guardian-pin-dialog";
import { Facts } from "~/components/display/fact-list";
import { MoneyResult } from "~/components/flow/money-result";
import { Failure } from "~/components/forms/form-sheet";

import { payoutApi, payoutPort } from "../hooks/payout-api";
import { useReceipt } from "../hooks/use-receipt";
import { blocks, deskRequest, reasons } from "../model/payout";

/** One balance to hand over: check it, let the guardian confirm with their PIN, then the receipt. */
export function PaySheet({
  unit,
  due,
  mayPay,
  onClose,
}: {
  unit: string;
  due: DuePayout;
  mayPay: boolean;
  onClose: () => void;
}) {
  const [confirming, confirm] = useState(false);
  const [payment, paid] = useState<Payout>();
  const payable = mayPay && !due.blocked;
  const sources = useQuery({
    queryKey: ["cash", unit, "payouts", "sources"],
    queryFn: () => payoutApi.sources(unit),
    enabled: payable,
  });
  const [chosen, choose] = useState<string>();
  const source = sources.data?.find(({ id }) => id === chosen) ?? sources.data?.[0];
  const port = useMemo(() => payoutPort(due, source?.id ?? "", paid), [due, source?.id]);
  const who = [due.studentName, due.className].filter(Boolean).join(", ");

  return (
    <>
      <Sheet open={!confirming} onOpenChange={(visible) => !visible && onClose()}>
        <SheetContent aria-describedby={undefined}>
          <SheetHeader>
            <SheetTitle>{m.payout_pay_title()}</SheetTitle>
          </SheetHeader>
          <SheetBody>
            {payment ? (
              <Result unit={unit} payment={payment} who={who} onClose={onClose} />
            ) : (
              <Handover
                due={due}
                payable={payable}
                sources={sources}
                source={source}
                choose={choose}
              />
            )}
          </SheetBody>
          {payable && !payment && (
            <SheetFooter>
              <Button variant="ghost" onClick={onClose}>
                {m.period_cancel()}
              </Button>
              <Button
                variant="primary"
                className="sm:ml-auto"
                disabled={!source}
                loading={sources.isPending}
                onClick={() => confirm(true)}
              >
                <ShieldCheckIcon aria-hidden />
                {m.payout_confirm()}
              </Button>
            </SheetFooter>
          )}
        </SheetContent>
      </Sheet>
      {confirming && source && (
        <GuardianPinDialog
          unit={unit}
          request={deskRequest(due)}
          port={port}
          payment={[
            [m.withdrawal_col_student(), who],
            [m.withdrawal_pin_for(), m.payout_pin_for()],
            [m.withdrawal_form_amount(), formatRupiah(due.amount)],
            [m.withdrawal_fact_balance_after(), formatRupiah(0)],
          ]}
          onClose={() => confirm(false)}
          onDecided={() => confirm(false)}
        />
      )}
    </>
  );
}

/** What is handed over and from which cash, before the guardian confirms. */
function Handover({
  due,
  payable,
  sources,
  source,
  choose,
}: {
  due: DuePayout;
  payable: boolean;
  sources: UseQueryResult<CustodyAccount[]>;
  source: CustodyAccount | undefined;
  choose: (id: string) => void;
}) {
  const options = sources.data ?? [];
  const name = due.studentName ?? "-";
  return (
    <div className="@container flex flex-col gap-4">
      <DetailHeader
        visual={<Avatar name={name} size="lg" aria-hidden />}
        title={name}
        facts={due.className && <Tag>{due.className}</Tag>}
        figure={<Money value={due.amount} size="lg" />}
        figureLabel={m.payout_whole_balance()}
      />
      {due.blocked && <Notice tone="warning" title={blocks[due.blocked].full()} />}
      <Facts
        items={[
          { label: m.payout_col_reason(), value: reasons[due.reason]() },
          ...(due.leftOn
            ? [
                {
                  label: m.payout_left_on(),
                  value: formatDate(new Date(due.leftOn)),
                },
              ]
            : []),
          ...(options.length === 1 && source
            ? [{ label: m.payout_source(), value: source.label }]
            : []),
        ]}
      />
      {payable && options.length > 1 && source && (
        <Field label={m.payout_source()}>
          <Select
            value={source.id}
            onValueChange={choose}
            options={options.map(({ id, label }) => ({ value: id, label }))}
          />
        </Field>
      )}
      <Failure
        text={
          sources.isError
            ? errorMessage(sources.error)
            : sources.data?.length === 0
              ? m.payout_no_source()
              : undefined
        }
      />
    </div>
  );
}

function Result({
  unit,
  payment,
  who,
  onClose,
}: {
  unit: string;
  payment: Payout;
  who: string;
  onClose: () => void;
}) {
  const receipt = useReceipt(unit, payment);
  return (
    <MoneyResult
      title={m.payout_done()}
      who={who}
      amount={payment.amount}
      receiptLabel={m.withdrawal_done_receipt()}
      receiptNumber={payment.receiptNumber}
      next={payment.closedAccount ? m.payout_done_closed() : m.payout_done_next()}
      actions={
        <>
          <Button variant="primary" onClick={() => void receipt.download()}>
            <PrinterIcon aria-hidden />
            {m.withdrawal_print_receipt()}
          </Button>
          <Button onClick={onClose}>{m.payout_done_back()}</Button>
          <Failure text={receipt.failed ? m.error_unexpected() : undefined} />
        </>
      }
    />
  );
}
