import { formatDateTime, formatRupiah, formatTime, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ApprovalBlock } from "@cendekia/ui/components/approval-block";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tag } from "@cendekia/ui/components/tag";
import { PrinterIcon, ShieldCheckIcon, XIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";

import { Money } from "~/components/dashboard/money";
import { FlowTrail } from "~/components/flow/flow-trail";
import { MoneyResult } from "~/components/flow/money-result";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";
import { useRepositories } from "~/providers/repositories";

import { canVerifyAtDesk, type WithdrawalRequest } from "../model/withdrawal-repository";
import { DeskBadge, statusMeta } from "./desk-status";

type Props = {
  unit: string;
  request: WithdrawalRequest;
  justDecided: boolean;
  canApprove: boolean;
  canCancel: boolean;
  onClose: () => void;
  onOpenPin: () => void;
  onChanged: (request: WithdrawalRequest) => void;
};

/** One request: what was asked, who acts next, and the actions this person has. */
export function WithdrawalDetailSheet(props: Props) {
  const { unit, request, onClose, onChanged } = props;
  const zone = useQuery(unitZoneQuery(unit));
  const timeZone = asTimeZone(zone.data);
  const receipt = useReceipt(unit, request);
  const cancel = useCancel(unit, request, onChanged);
  const result = props.justDecided && request.status === "approved";

  return (
    <Sheet open onOpenChange={(open) => !open && !cancel.write.busy && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.withdrawal_sheet_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          {result ? (
            <Paid request={request} receipt={receipt} onClose={onClose} />
          ) : (
            <Details
              request={request}
              timeZone={timeZone}
              cancel={cancel}
              receiptFailed={receipt.failed}
            />
          )}
        </SheetBody>
        {!result && (
          <Actions {...props} cancel={cancel} onReceipt={() => void receipt.download()} />
        )}
      </SheetContent>
    </Sheet>
  );
}

function useReceipt(unit: string, request: WithdrawalRequest) {
  const { withdrawals } = useRepositories();
  const [failed, setFailed] = useState(false);
  const download = async () => {
    setFailed(false);
    try {
      const url = URL.createObjectURL(await withdrawals.receipt(unit, request.id));
      const link = document.createElement("a");
      link.href = url;
      link.download = `${request.receiptNumber ?? "bukti-penarikan"}.pdf`;
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    } catch {
      setFailed(true);
    }
  };
  return { failed, download };
}

function useCancel(
  unit: string,
  request: WithdrawalRequest,
  onChanged: (request: WithdrawalRequest) => void,
) {
  const { withdrawals } = useRepositories();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [short, setShort] = useState(false);
  const [offline, setOffline] = useState(false);
  const write = useCashWrite<WithdrawalRequest>(unit, (done) => {
    setOpen(false);
    onChanged(done);
  });
  const send = () => {
    const text = reason.trim();
    setShort(text.length < 10);
    if (text.length < 10) return;
    setOffline(!navigator.onLine);
    if (!navigator.onLine) return;
    write.send((headers) => withdrawals.cancel(request.id, text, headers), request.version);
  };
  return { open, setOpen, reason, setReason, short, offline, write, send };
}

type Cancel = ReturnType<typeof useCancel>;

function Paid({
  request,
  receipt,
  onClose,
}: {
  request: WithdrawalRequest;
  receipt: ReturnType<typeof useReceipt>;
  onClose: () => void;
}) {
  const actions = (
    <>
      <Button variant="primary" onClick={() => void receipt.download()}>
        <PrinterIcon aria-hidden />
        {m.withdrawal_print_receipt()}
      </Button>
      <Button onClick={onClose}>{m.withdrawal_done_close()}</Button>
      {receipt.failed && <p role="alert">{m.error_unexpected()}</p>}
    </>
  );
  return (
    <MoneyResult
      title={m.withdrawal_done_paid()}
      who={[request.student, request.className].filter(Boolean).join(", ")}
      amount={request.amount}
      receiptLabel={m.withdrawal_done_receipt()}
      receiptNumber={request.receiptNumber}
      next={m.withdrawal_next_paid()}
      actions={actions}
    />
  );
}

function factsOf(request: WithdrawalRequest, timeZone: TimeZone) {
  const pending = request.status === "pending";
  const facts: { label: string; value: string }[] = [];
  if (request.balance !== null) {
    facts.push({
      label: m.withdrawal_fact_balance_now(),
      value: formatRupiah(request.balance),
    });
    if (pending)
      facts.push({
        label: m.withdrawal_fact_balance_after(),
        value: formatRupiah(request.balance - request.amount),
      });
  }
  facts.push({ label: m.withdrawal_fact_source(), value: request.sourceLabel ?? "-" });
  if (pending)
    facts.push({
      label: m.withdrawal_fact_expires(),
      value: formatDateTime(new Date(request.expiresAt), { timeZone }),
    });
  return facts;
}

function nextStep(request: WithdrawalRequest): string {
  if (request.status === "approved") return m.withdrawal_next_paid();
  if (request.status === "declined") return m.withdrawal_next_declined();
  if (request.status === "cancelled") return m.withdrawal_next_cancelled();
  if (request.status === "expired") return m.withdrawal_next_expired();
  if (request.requestedByViewer === null) return m.withdrawal_requester_unknown();
  return request.requestedByViewer ? m.withdrawal_next_desk() : m.withdrawal_next_desk_you();
}

function Details({
  request,
  timeZone,
  cancel,
  receiptFailed,
}: {
  request: WithdrawalRequest;
  timeZone: TimeZone;
  cancel: Cancel;
  receiptFailed: boolean;
}) {
  const header = useMemo(
    () => ({
      visual: <Avatar name={request.student} size="lg" aria-hidden />,
      status: <DeskBadge status={request.status} />,
      facts: (
        <>
          {request.className && (
            <Tag>{m.withdrawal_class_tag({ classCode: request.className })}</Tag>
          )}
          {request.receiptNumber && <Tag>{request.receiptNumber}</Tag>}
        </>
      ),
      figure: <Money value={request.amount} size="lg" />,
    }),
    [request],
  );
  return (
    <div className="@container flex flex-col gap-5">
      <DetailHeader title={request.student} figureLabel={m.withdrawal_col_amount()} {...header} />
      <FactGrid items={factsOf(request, timeZone)} />
      {(request.note || request.cancelReason) && (
        <p className="text-sm text-muted-foreground">{request.cancelReason ?? request.note}</p>
      )}
      <Approval request={request} timeZone={timeZone} />
      <FlowTrail done={statusMeta(request.status).label} next={nextStep(request)} />
      {cancel.open && (
        <Field
          label={m.withdrawal_cancel_reason()}
          error={cancel.short ? m.withdrawal_cancel_reason_short() : undefined}
        >
          <Input
            ref={focusOnMount}
            value={cancel.reason}
            maxLength={200}
            disabled={cancel.write.busy}
            onChange={(event) => cancel.setReason(event.target.value)}
          />
        </Field>
      )}
      {cancel.offline && (
        <p role="alert" className="text-sm text-destructive-ink">
          {m.withdrawal_offline()}
        </p>
      )}
      {receiptFailed && <p role="alert">{m.error_unexpected()}</p>}
      <CashWriteState write={cancel.write} />
    </div>
  );
}

const focusOnMount = (node: HTMLInputElement | null) => node?.focus();

const guardianState = {
  pending: "waiting",
  approved: "done",
  declined: "rejected",
  cancelled: "waiting",
  expired: "waiting",
} as const;

function Approval({ request, timeZone }: { request: WithdrawalRequest; timeZone: TimeZone }) {
  const pending = request.status === "pending";
  return (
    <section>
      <h2 className="mb-2 text-sm font-medium">{m.withdrawal_approval_heading()}</h2>
      <ApprovalBlock
        parties={[
          {
            role: m.withdrawal_party_requester(),
            name: request.requester ?? "-",
            // A pending request is from today, so the time is enough and leaves room for the name.
            when: (pending ? formatTime : formatDateTime)(new Date(request.requestedAt), {
              timeZone,
            }),
            state: "done",
          },
          {
            role: m.withdrawal_party_guardian(),
            name: m.withdrawal_party_pin_desk(),
            state: guardianState[request.status],
          },
        ]}
        note={pending && request.requestedByViewer ? m.withdrawal_same_requester_note() : undefined}
      />
    </section>
  );
}

function Actions({
  request,
  canApprove,
  canCancel,
  cancel,
  onOpenPin,
  onReceipt,
}: Props & { cancel: Cancel; onReceipt: () => void }) {
  if (request.status === "approved") {
    return (
      <SheetFooter>
        <Button variant="primary" className="sm:ml-auto" onClick={onReceipt}>
          <PrinterIcon aria-hidden />
          {m.withdrawal_print_receipt()}
        </Button>
      </SheetFooter>
    );
  }
  const canRunPin = canVerifyAtDesk(request, canApprove);
  if (request.status !== "pending" || !(canRunPin || canCancel)) return null;
  if (cancel.open) {
    return (
      <SheetFooter>
        <Button variant="ghost" disabled={cancel.write.busy} onClick={() => cancel.setOpen(false)}>
          {m.withdrawal_keep()}
        </Button>
        <Button
          variant="danger"
          className="sm:ml-auto"
          loading={cancel.write.busy && !cancel.write.retry}
          onClick={cancel.send}
        >
          {m.withdrawal_cancel_confirm()}
        </Button>
      </SheetFooter>
    );
  }
  return (
    <SheetFooter>
      {canCancel && (
        <Button variant="danger" onClick={() => cancel.setOpen(true)}>
          <XIcon aria-hidden />
          {m.withdrawal_cancel()}
        </Button>
      )}
      {canRunPin && (
        <Button variant="primary" className="sm:ml-auto" onClick={onOpenPin}>
          <ShieldCheckIcon aria-hidden />
          {m.withdrawal_pin_action()}
        </Button>
      )}
    </SheetFooter>
  );
}
