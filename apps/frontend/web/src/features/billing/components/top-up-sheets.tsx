import { CreateTopUpRequestBody } from "@cendekia/contracts/billing";
import { formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { XIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { DiscardDialog } from "~/components/desk/discard-dialog";
import { FlowTrail } from "~/components/flow/flow-trail";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";
import { useRepositories } from "~/providers/repositories";

import type { Wallet } from "../model/billing-repository";

type Request = Wallet["requests"][number];

/** Asks Cendekia for a top-up; no money moves until the transfer is verified (spec 0032 UX-003). */
export function TopUpFormSheet({ unit, onClose }: { unit: string; onClose: () => void }) {
  const { billing } = useRepositories();
  const [amount, setAmount] = useState(0);
  const [tried, setTried] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [sent, setSent] = useState<Request | null>(null);
  const write = useCashWrite<Request>(unit, setSent);
  const valid = CreateTopUpRequestBody.safeParse({ amount }).success;
  const close = () => {
    if (write.busy) return;
    if (amount > 0 && !sent) setLeaving(true);
    else onClose();
  };
  return (
    <Dialog open onOpenChange={(open) => !open && close()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.prepaid_request()}</DialogTitle>
          <DialogDescription>{m.prepaid_request_desc()}</DialogDescription>
        </DialogHeader>
        <form
          className="contents"
          onSubmit={(event) => {
            event.preventDefault();
            setTried(true);
            if (!valid) {
              event.currentTarget.querySelector("input")?.focus();
              return;
            }
            write.send((headers) =>
              billing.request(unit, amount, headers["Idempotency-Key"] ?? crypto.randomUUID()),
            );
          }}
        >
          <DialogBody className="flex flex-col gap-4">
            {sent ? (
              <FlowTrail
                done={m.prepaid_request_sent({ reference: sent.reference })}
                next={m.prepaid_sent()}
              />
            ) : (
              <fieldset disabled={write.busy} className="min-w-0">
                <Field
                  label={m.prepaid_request_amount()}
                  hint={m.prepaid_range()}
                  error={tried && !valid ? m.prepaid_request_amount_error() : undefined}
                >
                  <RupiahInput value={amount} onValueChange={setAmount} />
                </Field>
              </fieldset>
            )}
            <CashWriteState write={write} />
          </DialogBody>
          <DialogFooter>
            {sent ? (
              <Button variant="primary" className="sm:ml-auto" onClick={onClose}>
                {m.withdrawal_done_close()}
              </Button>
            ) : (
              <Button
                type="submit"
                variant="primary"
                className="sm:ml-auto"
                loading={write.busy && !write.retry}
              >
                {m.prepaid_request_submit()}
              </Button>
            )}
          </DialogFooter>
        </form>
      </DialogContent>
      <DiscardDialog
        body={m.prepaid_request_discard()}
        open={leaving}
        onOpenChange={setLeaving}
        onDiscard={onClose}
      />
    </Dialog>
  );
}

/** One waiting request: the reference to quote, what happens next, and the way to withdraw it. */
export function TopUpSheet({
  unit,
  request,
  canCancel,
  onClose,
}: {
  unit: string;
  request: Request;
  canCancel: boolean;
  onClose: () => void;
}) {
  const { billing } = useRepositories();
  const zone = useQuery(unitZoneQuery(unit));
  const [confirming, setConfirming] = useState(false);
  const write = useCashWrite<void>(unit, onClose);
  const cancel = () => {
    if (!confirming) {
      setConfirming(true);
      return;
    }
    write.send((headers) =>
      billing.cancel(unit, request.id, headers["Idempotency-Key"] ?? crypto.randomUUID()),
    );
  };
  return (
    <Dialog open onOpenChange={(open) => !open && !write.busy && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.prepaid_requests()}</DialogTitle>
        </DialogHeader>
        <DialogBody className="@container flex flex-col gap-4">
          <Badge tone="warning" className="self-start">
            {m.prepaid_pending()}
          </Badge>
          <FactGrid
            items={[
              { label: m.prepaid_request_amount(), value: formatRupiah(request.amount) },
              { label: m.prepaid_request_reference(), value: request.reference },
              {
                label: m.prepaid_requested_at(),
                value: formatDateTime(new Date(request.requestedAt), {
                  timeZone: asTimeZone(zone.data),
                }),
              },
            ]}
          />
          <FlowTrail done={m.prepaid_pending()} next={m.prepaid_sent()} />
          <CashWriteState write={write} />
        </DialogBody>
        {canCancel && (
          <DialogFooter>
            {confirming && (
              <Button variant="ghost" disabled={write.busy} onClick={() => setConfirming(false)}>
                {m.prepaid_cancel_keep()}
              </Button>
            )}
            <Button
              variant={confirming ? "danger" : "secondary"}
              className="sm:ml-auto"
              loading={write.busy && !write.retry}
              onClick={cancel}
            >
              <XIcon aria-hidden />
              {confirming ? m.prepaid_cancel_confirm() : m.prepaid_cancel_action()}
            </Button>
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
  );
}
