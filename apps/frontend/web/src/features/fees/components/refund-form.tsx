import { ApiError } from "@cendekia/api-client";
import type {
  CollectionRefund,
  CollectionRefundCreate,
  FeeDecision,
  GatewayPayment,
} from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DialogBody, DialogFooter } from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { FormFrame } from "@cendekia/ui/components/form-frame";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { CheckIcon, PaperPlaneTiltIcon, XIcon } from "@phosphor-icons/react";
import { type Ref, useRef, useState } from "react";
import { toast } from "sonner";

import { problemCode } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { useCashWrite } from "~/hooks/use-cash-write";
import { momentText } from "~/lib/day-text";

import { decideRefund, requestRefund } from "../hooks/fees-api";
import { refundReason, refundFits, refundDecision } from "../model/refund";
import { decisionReasons, options } from "../model/words";
import { useRefresh } from "./fee-list";
import { channelName, refundReasons } from "./gateway-labels";
import { PaymentWriteState, usePaymentConnection } from "./payment-write-state";

type Props = { unit: string; onClose: () => void; onSaved: () => void };
type Review =
  | { payment: GatewayPayment; request?: never }
  | { request: CollectionRefund; payment?: never };

function savedMessage(result: CollectionRefund) {
  return result.status === "pending"
    ? m.fee_online_refund_sent()
    : result.status === "approved"
      ? m.fee_online_refund_decided()
      : m.fee_online_refund_rejected();
}

function RequestFields({
  payment,
  amount,
  reason,
  input,
  error,
  onAmount,
  onReason,
}: {
  payment: GatewayPayment;
  amount: number;
  reason: CollectionRefundCreate["reason"];
  input: Ref<HTMLInputElement>;
  error?: string;
  onAmount: (v: number) => void;
  onReason: (v: CollectionRefundCreate["reason"]) => void;
}) {
  return (
    <>
      <Facts
        items={[
          { label: m.fee_paid_how(), value: channelName(payment.channel) },
          { label: m.fee_received_on(), value: momentText(payment.receivedAt) },
          { label: m.fee_online_amount(), value: formatRupiah(payment.amount) },
          { label: m.fee_online_applied(), value: formatRupiah(payment.applied) },
          {
            label: m.fee_online_available(),
            value: formatRupiah(payment.available),
            strong: true,
          },
        ]}
      />
      <Field label={m.fee_online_refund_amount()} error={error}>
        <RupiahInput ref={input} name="amount" required value={amount} onValueChange={onAmount} />
      </Field>
      <Field label={m.fee_correct_reason()}>
        <Select
          value={reason}
          options={options(refundReasons)}
          onValueChange={(v) => {
            onReason(v as CollectionRefundCreate["reason"]);
          }}
        />
      </Field>
    </>
  );
}
function ReviewFields({
  request,
  decision,
  error,
  onDecision,
}: {
  request: CollectionRefund;
  decision?: FeeDecision["decisionReason"];
  error?: string;
  onDecision: (v: FeeDecision["decisionReason"]) => void;
}) {
  return (
    <>
      <Facts
        items={[
          {
            label: m.fee_online_refund_amount(),
            value: formatRupiah(request.amount),
            strong: true,
          },
          {
            label: m.fee_online_maker(),
            value: request.requestedByName || request.requestedBy,
          },
          { label: m.fee_paid_how(), value: channelName(request.channel) },
          { label: m.fee_online_payment_id(), value: request.paymentId },
          { label: m.fee_correct_reason(), value: refundReasons[request.reason]() },
        ]}
      />
      <p className="text-sm text-muted-foreground">
        {request.disputed ? m.fee_online_disputed_help() : m.fee_online_refund_note()}
      </p>
      <Field label={m.fee_decision()} error={error}>
        <Select
          name="decision"
          required
          placeholder={m.search_select_prompt()}
          value={decision}
          options={options(decisionReasons).filter(
            (o) => !request.disputed || o.value !== "evidence_confirmed",
          )}
          onValueChange={(v) => {
            onDecision(v as FeeDecision["decisionReason"]);
          }}
        />
      </Field>
    </>
  );
}

function ActionLabel({
  request,
  decision,
}: {
  request?: CollectionRefund;
  decision?: FeeDecision;
}) {
  return !request ? (
    <>
      <PaperPlaneTiltIcon aria-hidden />
      {m.fee_online_request()}
    </>
  ) : decision?.decision === "reject" ? (
    <>
      <XIcon aria-hidden />
      {m.fee_reject()}
    </>
  ) : (
    <>
      <CheckIcon aria-hidden />
      {decision ? m.fee_approve() : m.fee_online_refund_review()}
    </>
  );
}

function useRefundWrite(unit: string, onSaved: () => void) {
  const refresh = useRefresh(unit);
  const write = useCashWrite<CollectionRefund>(unit, (result) => {
    refresh();
    toast.success(savedMessage(result));
    onSaved();
  });
  const stale =
    write.error instanceof ApiError && (write.error.status === 412 || write.error.status === 409);
  return { write, stale, refresh };
}

const refusal = (error: unknown) =>
  problemCode(error) === "fee-count-pending" ? m.fee_count_wait() : m.fee_online_refund_changed();

export function RefundForm({ unit, payment, request, onClose, onSaved }: Props & Review) {
  const [amount, setAmount] = useState(payment?.available ?? 0);
  const [reason, setReason] = useState<CollectionRefundCreate["reason"]>(
    refundReason(payment?.reason),
  );
  const [decision, setDecision] = useState<FeeDecision["decisionReason"]>();
  const [touched, touch] = useState(false);
  const [tooMuch, setTooMuch] = useState(false);
  const ref = useRef<HTMLInputElement>(null);
  const { check, clear, errors } = useFormCheck();
  const online = usePaymentConnection();
  const { write, stale, refresh } = useRefundWrite(unit, onSaved);
  const answer = refundDecision(!!request?.disputed, decision);
  const rejecting = answer?.decision === "reject";
  const changed = () => {
    touch(true);
    clear();
    setTooMuch(false);
  };
  const close = () => {
    if (stale) refresh();
    onClose();
  };
  return (
    <FormFrame
      surface="dialog"
      title={payment ? m.fee_online_request() : m.fee_online_refund_review()}
      busy={write.busy}
      touched={touched && !stale}
      onClose={close}
    >
      <form
        className="contents"
        noValidate
        autoComplete="off"
        onSubmit={(e) => {
          e.preventDefault();
          if (!online) return;
          if (stale || !check(e.currentTarget)) return;
          if (payment) {
            if (!refundFits(payment.available, amount)) {
              setTooMuch(true);
              ref.current?.focus();
              return;
            }
            write.send((headers) =>
              requestRefund({ captureId: payment.id, amount, reason }, headers),
            );
          } else if (answer) {
            write.send((headers) => decideRefund(request.id, answer, headers), request.version);
          }
        }}
      >
        <DialogBody>
          <fieldset disabled={write.busy || stale} className="grid min-w-0 gap-3">
            {payment ? (
              <RequestFields
                payment={payment}
                amount={amount}
                reason={reason}
                input={ref}
                error={
                  tooMuch
                    ? m.fee_online_refund_limit({ amount: formatRupiah(payment.available) })
                    : errors.amount
                }
                onAmount={(v) => {
                  changed();
                  setAmount(v);
                }}
                onReason={(v) => {
                  changed();
                  setReason(v);
                }}
              />
            ) : (
              <ReviewFields
                request={request}
                decision={decision}
                error={errors.decision}
                onDecision={(v) => {
                  changed();
                  setDecision(v);
                }}
              />
            )}
          </fieldset>
          {stale ? (
            <p role="alert" className="text-sm text-destructive-ink">
              {refusal(write.error)}
            </p>
          ) : (
            <PaymentWriteState online={online} write={write} />
          )}
        </DialogBody>
        <DialogFooter>
          <Button type="button" variant="ghost" disabled={write.busy} onClick={close}>
            {m.period_cancel()}
          </Button>
          {!write.retry && !stale && (
            <Button
              type="submit"
              disabled={!online}
              variant={rejecting ? "danger" : "primary"}
              loading={write.busy}
            >
              <ActionLabel request={request} decision={answer} />
            </Button>
          )}
        </DialogFooter>
      </form>
    </FormFrame>
  );
}
