import type {
  ChildBill,
  CollectionInstruction,
  CollectionRequest,
} from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { ArrowsClockwiseIcon, BankIcon, CopyIcon, QrCodeIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { toast } from "sonner";

import { useCommand } from "~/components/forms/use-command";
import { momentText } from "~/lib/day-text";

import { billsQuery, instructionQuery, requestInstruction } from "../hooks/bill-api";
import { billActions } from "../model/bill-actions";
import { dayText } from "../model/periods";

type Props = { child: string; bill: ChildBill; canPay: boolean; close: () => void };
type Channel = CollectionRequest["channel"];

export function BillDialog({ child, bill, canPay, close }: Props) {
  const [order, setOrder] = useState(bill.instructionId);
  const [channel, choose] = useState<Channel>("va");
  const client = useQueryClient();
  const command = useCommand<Channel, CollectionInstruction>({
    send: (key, rail) =>
      requestInstruction(child, key, { invoiceId: bill.id, version: bill.version, channel: rail }),
    done: (instruction) => {
      client.setQueryData(instructionQuery(child, instruction.id).queryKey, instruction);
      setOrder(instruction.id);
      void client.invalidateQueries({ queryKey: billsQuery(child).queryKey, exact: true });
    },
  });
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !command.busy) close();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{bill.title}</DialogTitle>
          <DialogDescription>{m.fee_due_on({ date: dayText(bill.dueOn) })}</DialogDescription>
        </DialogHeader>
        {order ? (
          <PaymentStatus
            child={child}
            order={order}
            bill={bill}
            canPay={canPay}
            close={close}
            change={() => setOrder(undefined)}
          />
        ) : (
          <>
            <DialogBody className="flex flex-col gap-4">
              <div>
                <p className="text-sm text-muted-foreground">{m.fee_online_balance()}</p>
                <strong className="text-xl tabular-nums">{formatRupiah(bill.balance)}</strong>
              </div>
              <fieldset className="flex flex-col gap-2" disabled={command.busy}>
                <legend className="mb-2 text-sm font-medium">{m.fee_online_choose()}</legend>
                {(["va", "qris"] as const).map((rail) => (
                  <label
                    key={rail}
                    className="flex min-h-12 cursor-pointer items-center gap-3 rounded-lg border px-3 text-sm has-checked:border-primary has-focus-visible:shadow-focus"
                  >
                    <input
                      type="radio"
                      className="size-4 accent-primary"
                      name="method"
                      checked={rail === channel}
                      onChange={() => {
                        command.changed();
                        choose(rail);
                      }}
                    />
                    {rail === "va" ? (
                      <>
                        <BankIcon aria-hidden />
                        {m.fee_online_va()}
                      </>
                    ) : (
                      <>
                        <QrCodeIcon aria-hidden />
                        {m.fee_online_qr()}
                      </>
                    )}
                  </label>
                ))}
              </fieldset>
              <p className="text-sm">{m.fee_online_trial()}</p>
              {command.busy && <output>{m.fee_online_preparing()}</output>}
              {command.failure && (
                <p role="alert" className="text-sm text-destructive-ink">
                  {command.failure}
                </p>
              )}
            </DialogBody>
            <DialogFooter>
              <Button
                variant="primary"
                className="min-h-11"
                loading={command.busy}
                onClick={() => command.run(channel)}
              >
                <ReceiptMethod channel={channel} />
                {m.fee_online_instruction()}
              </Button>
            </DialogFooter>
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
function ReceiptMethod({ channel }: { channel: Channel }) {
  return channel === "va" ? <BankIcon aria-hidden /> : <QrCodeIcon aria-hidden />;
}

const states = {
  pending: m.fee_online_pending,
  expired: m.fee_online_expired,
  partial: m.fee_online_partial,
  paid: m.fee_online_paid,
  changed: m.fee_online_changed,
  review: m.fee_online_unavailable,
};

function useInstruction(child: string, order: string, bill: ChildBill, canPay: boolean) {
  const query = useQuery(instructionQuery(child, order));
  const info = query.data;
  const expiry = info?.status === "pending" ? info.expiresAt : undefined;
  const { refetch } = query;
  const client = useQueryClient();
  const actions = info && billActions(info.status, bill.balance, canPay);
  const changed = actions?.reloadBills;
  useEffect(() => {
    if (changed)
      void client.invalidateQueries({ queryKey: billsQuery(child).queryKey, exact: true });
  }, [changed, client, child]);
  useEffect(() => {
    if (!expiry) return undefined;
    const timer = window.setTimeout(
      () => void refetch(),
      Math.max(1000, Date.parse(expiry) - Date.now() + 1000),
    );
    return () => window.clearTimeout(timer);
  }, [expiry, refetch]);
  return { query, actions };
}
function PaymentStatus({
  child,
  order,
  bill,
  canPay,
  change,
  close,
}: Props & { order: string; change: () => void }) {
  const { query, actions } = useInstruction(child, order, bill, canPay);
  const { refetch, data: info } = query;
  if (query.isError)
    return (
      <DialogBody>
        <ErrorState onRetry={() => void refetch()} />
      </DialogBody>
    );
  if (!info || !actions)
    return (
      <DialogBody>
        <Skeleton className="h-40" />
      </DialogBody>
    );
  const { status } = info;
  const pending = status === "pending";
  async function check() {
    const answer = await refetch();
    if (answer.data?.status === "pending" && !answer.error) toast.message(m.fee_online_recheck());
  }
  return (
    <>
      <InstructionDetails info={info} title={bill.title} />
      <DialogFooter>
        {actions.request && (
          <Button className="min-h-11" onClick={change}>
            {pending ? m.fee_online_other() : m.fee_online_new()}
          </Button>
        )}
        {actions.refresh ? (
          <Button
            variant="primary"
            className="min-h-11"
            loading={query.isFetching}
            onClick={() => void check()}
          >
            <ArrowsClockwiseIcon aria-hidden />
            {m.fee_online_check()}
          </Button>
        ) : (
          <Button className="min-h-11" onClick={close}>
            {m.fee_online_close()}
          </Button>
        )}
      </DialogFooter>
    </>
  );
}

function Instrument({ info, bill }: { info: CollectionInstruction; bill: string }) {
  const [failed, setFailed] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(info.virtualAccount ?? "");
      toast.success(m.fee_online_copied());
    } catch {
      setFailed(true);
    }
  };
  return (
    <>
      <div>
        <p className="text-muted-foreground">{m.fee_online_recipient()}</p>
        <strong>{info.merchant}</strong>
      </div>
      <strong className="text-xl tabular-nums">{formatRupiah(info.amount)}</strong>
      {info.virtualAccount && (
        <div className="flex w-full flex-col items-start gap-2 rounded-lg bg-subtle p-3">
          <p className="font-medium">{m.fee_online_va()}</p>
          <span className="font-mono break-all select-all">{info.virtualAccount}</span>
          <Button className="min-h-11" onClick={() => void copy()}>
            <CopyIcon aria-hidden />
            {m.fee_online_copy()}
          </Button>
          {failed && <p role="alert">{m.fee_online_copy_error()}</p>}
        </div>
      )}
      {info.qrCode && (
        <img
          className="w-48 max-w-full self-center"
          src={`data:image/png;base64,${info.qrCode}`}
          alt={m.fee_online_code({ bill })}
        />
      )}
      <p className="tabular-nums">{m.fee_online_deadline({ time: momentText(info.expiresAt) })}</p>
      <p>{m.fee_online_trial()}</p>
    </>
  );
}

function InstructionDetails({ info, title }: { info: CollectionInstruction; title: string }) {
  const { receipt, status } = info;
  const pending = status === "pending";
  return (
    <DialogBody className="flex flex-col items-start gap-4 text-sm">
      <Badge tone={receipt ? "success" : pending ? "neutral" : "warning"}>{states[status]()}</Badge>
      {receipt ? (
        <div className="flex w-full flex-col gap-2 wrap-anywhere">
          <h3 className="font-semibold">{m.fee_online_receipt({ number: receipt.number })}</h3>
          <p>{receipt.unitName}</p>
          <p>{receipt.studentDisplay}</p>
          <p>{dayText(receipt.issuedOn)}</p>
          <strong className="text-xl tabular-nums">{formatRupiah(receipt.amount)}</strong>
          <p>
            {m.fee_online_remaining({
              amount: formatRupiah(receipt.lines[0]?.remainingBalanceAfter ?? 0),
            })}
          </p>
        </div>
      ) : null}
      {pending && <Instrument info={info} bill={title} />}
      {status === "review" && <p>{m.fee_online_review()}</p>}
    </DialogBody>
  );
}
