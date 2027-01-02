import { formatDateTime, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { ArrowLeftIcon, ArrowRightIcon, CheckIcon, XIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useRef, useState } from "react";

import { FlowTrail } from "~/components/flow/flow-trail";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";
import { useRepositories } from "~/providers/repositories";

import { isShort, minReason, type ApprovalItem } from "../model/approval-repository";
import { decidedText, itemTitle, kindMeta } from "./approval-text";

type Props = {
  unit: string;
  item: ApprovalItem;
  onHold: (busy: boolean) => void;
  onBack: () => void;
  onNext: (() => void) | undefined;
};

function useDecision(unit: string, item: ApprovalItem, onHold: Props["onHold"]) {
  const { approvals } = useRepositories();
  const [rejecting, setRejecting] = useState(false);
  const [reason, setReason] = useState("");
  const [short, setShort] = useState(false);
  const [outcome, setOutcome] = useState<"approved" | "rejected" | null>(null);
  const asked = useRef<"approved" | "rejected">("approved");
  const field = useRef<HTMLTextAreaElement>(null);
  const write = useCashWrite<void>(unit, () => setOutcome(asked.current), onHold);

  const approve = () => {
    asked.current = "approved";
    write.send((headers) => approvals.decide(item, { approve: true }, headers), item.version);
  };
  const reject = () => {
    const text = reason.trim();
    setShort(text.length < minReason);
    if (text.length < minReason) {
      field.current?.focus();
      return;
    }
    asked.current = "rejected";
    write.send(
      (headers) => approvals.decide(item, { approve: false, reason: text }, headers),
      item.version,
    );
  };
  return {
    rejecting,
    setRejecting,
    reason,
    setReason,
    short,
    outcome,
    field,
    write,
    approve,
    reject,
  };
}

type Flow = ReturnType<typeof useDecision>;

export function DecisionCard({ unit, item, onHold, onBack, onNext }: Props) {
  const zone = useQuery(unitZoneQuery(unit));
  const timeZone = asTimeZone(zone.data);
  const flow = useDecision(unit, item, onHold);
  const Icon = kindMeta[item.kind].icon;
  const icon = useMemo(() => <Icon aria-hidden />, [Icon]);
  const facts = [
    ...factsOf(item),
    { label: m.approval_requested_by(), value: item.requester ?? "-" },
    {
      label: m.approval_requested_at(),
      value: formatDateTime(new Date(item.requestedAt), { timeZone }),
    },
  ];
  return (
    <>
      <Button
        variant="ghost"
        className="mb-2 self-start @4xl:hidden pointer-coarse:min-h-11"
        disabled={flow.write.busy}
        onClick={onBack}
      >
        <ArrowLeftIcon aria-hidden />
        {m.approval_back()}
      </Button>
      <Card>
        <CardHeader icon={icon} title={itemTitle(item)} description={kindMeta[item.kind].label()} />
        <CardBody className="@container gap-4">
          <FactGrid items={facts} />
          {item.kind === "correction" && (
            <div className="text-sm">
              <p className="text-muted-foreground">{m.approvals_fact_reason()}</p>
              <p className="mt-1">{item.reason}</p>
            </div>
          )}
          {!flow.outcome && <Consequence item={item} />}
          {flow.outcome && (
            <FlowTrail
              done={decidedText(item, flow.outcome === "approved")}
              next={flow.outcome === "approved" ? nextStep(item) : m.approval_next_rejected()}
            />
          )}
          {flow.rejecting && !flow.outcome && (
            <Field
              label={m.approvals_reject_reason_label()}
              hint={m.approval_reason_hint()}
              error={flow.short ? m.approval_reason_short() : undefined}
            >
              <Textarea
                ref={flow.field}
                value={flow.reason}
                maxLength={200}
                disabled={flow.write.busy}
                onChange={(event) => flow.setReason(event.target.value)}
              />
            </Field>
          )}
          <CashWriteState write={flow.write} />
        </CardBody>
        {(!flow.outcome || onNext) && (
          <CardFooter actions>
            <Actions item={item} flow={flow} onNext={onNext} />
          </CardFooter>
        )}
      </Card>
    </>
  );
}

function Actions({
  item,
  flow,
  onNext,
}: {
  item: ApprovalItem;
  flow: Flow;
  onNext: (() => void) | undefined;
}) {
  const tall = "pointer-coarse:min-h-11";
  if (flow.outcome) {
    return onNext ? (
      <Button variant="primary" className={`ml-auto ${tall}`} onClick={onNext}>
        {m.approval_next_item()}
        <ArrowRightIcon aria-hidden />
      </Button>
    ) : null;
  }
  if (item.requestedByViewer) {
    return <p className="text-sm text-muted-foreground">{m.approvals_same_proposer_note()}</p>;
  }
  const sending = flow.write.busy && !flow.write.retry;
  if (flow.rejecting) {
    return (
      <div className="ml-auto flex flex-wrap gap-2">
        <Button
          variant="ghost"
          className={tall}
          disabled={flow.write.busy}
          onClick={() => flow.setRejecting(false)}
        >
          {m.approvals_action_cancel()}
        </Button>
        <Button variant="danger" className={tall} loading={sending} onClick={flow.reject}>
          <XIcon aria-hidden />
          {m.approval_reject_send()}
        </Button>
      </div>
    );
  }
  return (
    <div className="ml-auto flex flex-wrap gap-2">
      <Button
        className={tall}
        disabled={flow.write.busy}
        onClick={() => {
          flow.setRejecting(true);
          // The reason field mounts with this change; move there so the next key press lands in it.
          requestAnimationFrame(() => flow.field.current?.focus());
        }}
      >
        <XIcon aria-hidden />
        {m.approvals_action_reject()}
      </Button>
      <Button variant="primary" className={tall} loading={sending} onClick={flow.approve}>
        <CheckIcon aria-hidden />
        {m.approvals_action_approve()}
      </Button>
    </div>
  );
}

/** What approving will do, said before the button is pressed. */
function Consequence({ item }: { item: ApprovalItem }) {
  if (isShort(item)) {
    return (
      <p role="alert" className="text-sm text-destructive-ink">
        {m.approval_payment_short()}
      </p>
    );
  }
  const text =
    item.kind === "payment"
      ? m.approval_effect_payment()
      : item.kind === "correction"
        ? m.approval_effect_correction()
        : item.action === "deactivate"
          ? m.purpose_off_body()
          : m.purpose_on_body();
  return <p className="text-sm text-muted-foreground">{text}</p>;
}

function nextStep(item: ApprovalItem): string {
  if (item.kind === "payment") return m.approval_next_payment();
  if (item.kind === "correction") return m.approval_next_correction();
  return item.action === "deactivate" ? m.approval_next_off() : m.approval_next_on();
}

function factsOf(item: ApprovalItem): { label: string; value: string }[] {
  if (item.kind === "payment") {
    return [
      { label: m.approvals_fact_amount(), value: formatRupiah(item.amount) },
      { label: m.purpose_payment_field_purpose(), value: item.purpose },
      {
        label: m.approvals_fact_payable(),
        value: item.held === null ? "-" : formatRupiah(item.held),
      },
      { label: m.approvals_fact_paid_from(), value: item.sourceLabel ?? "-" },
      { label: m.purpose_payment_field_reference(), value: item.reference },
    ];
  }
  if (item.kind === "purpose") {
    return [
      {
        label: m.approvals_fact_limit(),
        value: item.maxAmount === null ? m.approvals_no_limit() : formatRupiah(item.maxAmount),
      },
      ...(item.action === "activate"
        ? []
        : [
            {
              label: m.approvals_fact_uses(),
              value: m.approvals_uses_count({ count: formatNumber(item.uses) }),
            },
          ]),
      ...(item.held ? [{ label: m.purpose_col_collected(), value: formatRupiah(item.held) }] : []),
    ];
  }
  return [
    { label: m.approval_receipt(), value: item.receiptNumber ?? "-" },
    { label: m.deduction_form_class(), value: item.className ?? "-" },
    { label: m.approval_before(), value: formatRupiah(item.before) },
    {
      label: m.approval_after(),
      value: item.after === null ? m.approval_cancel_deposit() : formatRupiah(item.after),
    },
  ];
}
