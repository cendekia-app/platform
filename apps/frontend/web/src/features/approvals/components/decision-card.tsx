import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { ArrowRightIcon, CheckIcon, XMarkIcon } from "@heroicons/react/20/solid";
import {
  AdjustmentsHorizontalIcon,
  BanknotesIcon,
  DocumentTextIcon,
  TagIcon,
} from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";

import { Money } from "~/components/dashboard/money";

import {
  canDecideApproval,
  type ApprovalDecision,
  type ApprovalItem,
  type DecisionRecord,
} from "../model/approval-repository";

type Props = {
  item: ApprovalItem;
  title: string;
  description: string;
  viewerName: string | null;
  canApprove: boolean;
  decided?: DecisionRecord;
  onDecide: (decision: ApprovalDecision, reason?: string) => void;
};

export function DecisionCard({
  item,
  title,
  description,
  viewerName,
  canApprove,
  decided,
  onDecide,
}: Props) {
  const [reason, setReason] = useState("");
  const [rejecting, setRejecting] = useState(false);

  const isSameProposer = viewerName === item.proposer;
  const allowedToDecide = canDecideApproval(item, viewerName, canApprove);

  const headerIcon = useMemo(() => {
    if (item.tab === "payments") return <BanknotesIcon aria-hidden />;
    if (item.tab === "purposes") return <TagIcon aria-hidden />;
    if (item.tab === "documents") return <DocumentTextIcon aria-hidden />;
    return <AdjustmentsHorizontalIcon aria-hidden />;
  }, [item.tab]);

  const statusBadge = useMemo(
    () =>
      decided ? (
        <Badge tone={decided.decision === "approved" ? "success" : "danger"}>
          {decided.decision === "approved"
            ? m.approvals_status_approved()
            : m.approvals_status_rejected()}
        </Badge>
      ) : (
        <Badge tone="info">{m.approvals_status_waiting()}</Badge>
      ),
    [decided],
  );

  return (
    <Card>
      <CardHeader icon={headerIcon} title={title} description={description} actions={statusBadge} />

      <CardBody>
        <ItemFacts item={item} />
      </CardBody>

      {!decided && (
        <CardFooter actions className="flex-col items-stretch py-4">
          {isSameProposer && (
            <p className="rounded-md bg-subtle px-3 py-2 text-sm text-muted-foreground">
              {m.approvals_same_proposer_note()}
            </p>
          )}
          {rejecting && (
            <Field
              label={m.approvals_reject_reason_label()}
              hint={m.approvals_reject_reason_hint()}
            >
              <Textarea
                value={reason}
                onChange={(event) => setReason(event.target.value)}
                placeholder={m.approvals_reject_reason_placeholder()}
              />
            </Field>
          )}
          <div className="flex flex-wrap items-center gap-2">
            {rejecting ? (
              <>
                <Button variant="ghost" onClick={() => setRejecting(false)}>
                  {m.approvals_action_cancel()}
                </Button>
                <Button
                  variant="danger"
                  className="ml-auto"
                  disabled={!allowedToDecide || !reason.trim()}
                  onClick={() => onDecide("rejected", reason.trim())}
                >
                  <XMarkIcon />
                  {m.approvals_action_reject_confirm()}
                </Button>
              </>
            ) : (
              <>
                <Button
                  variant="danger"
                  disabled={!allowedToDecide}
                  onClick={() => setRejecting(true)}
                >
                  <XMarkIcon />
                  {m.approvals_action_reject()}
                </Button>
                <Button
                  variant="primary"
                  className="ml-auto"
                  disabled={!allowedToDecide}
                  onClick={() => onDecide("approved")}
                >
                  <CheckIcon />
                  {m.approvals_action_approve()}
                </Button>
              </>
            )}
          </div>
        </CardFooter>
      )}
    </Card>
  );
}

function ItemFacts({ item }: { item: ApprovalItem }) {
  if (item.tab === "payments") {
    return (
      <dl className="grid content-start gap-4 text-sm sm:grid-cols-2">
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_amount()}</dt>
          <dd className="mt-1 font-medium">
            <Money value={item.amount} size="lg" />
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_payable()}</dt>
          <dd className="mt-1 font-medium">
            <Money value={item.payable} />
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_paid_from()}</dt>
          <dd className="mt-1 font-medium">{item.from}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_reference()}</dt>
          <dd className="mt-1 font-medium">{item.reference}</dd>
        </div>
      </dl>
    );
  }
  if (item.tab === "purposes") {
    return (
      <dl className="grid content-start gap-4 text-sm sm:grid-cols-2">
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_limit()}</dt>
          <dd className="mt-1 font-medium tabular">
            {item.max ? formatRupiah(item.max) : m.approvals_no_limit()}
          </dd>
        </div>
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_uses()}</dt>
          <dd className="mt-1 font-medium tabular">
            {m.approvals_uses_count({ count: formatNumber(item.uses) })}
          </dd>
        </div>
        <div className="sm:col-span-2">
          <dt className="text-muted-foreground">{m.approvals_fact_reason()}</dt>
          <dd className="mt-1 font-medium">{item.reason ?? "—"}</dd>
        </div>
      </dl>
    );
  }
  if (item.tab === "documents") {
    return (
      <dl className="grid content-start gap-4 text-sm sm:grid-cols-2">
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_doc_type()}</dt>
          <dd className="mt-1 font-medium">{item.templateName}</dd>
        </div>
        <div>
          <dt className="text-muted-foreground">{m.approvals_fact_doc_for()}</dt>
          <dd className="mt-1 font-medium">{item.scope}</dd>
        </div>
        <div className="sm:col-span-2">
          <dt className="text-muted-foreground">{m.approvals_fact_doc_number()}</dt>
          <dd className="mt-1 font-medium">{item.number ?? m.approvals_doc_number_pending()}</dd>
        </div>
      </dl>
    );
  }
  return (
    <dl className="grid content-start gap-4 text-sm sm:grid-cols-2">
      <div>
        <dt className="text-muted-foreground">{m.approvals_fact_change()}</dt>
        <dd className="mt-1 flex items-center gap-2 font-medium tabular">
          <span>{item.from}</span>
          <ArrowRightIcon className="size-4 text-muted-foreground" aria-hidden />
          <span>{item.to}</span>
        </dd>
      </div>
      <div>
        <dt className="text-muted-foreground">{m.approvals_fact_effective()}</dt>
        <dd className="mt-1 font-medium">{item.effective}</dd>
      </div>
      <div className="sm:col-span-2">
        <dt className="text-muted-foreground">{m.approvals_fact_reason()}</dt>
        <dd className="mt-1 font-medium">{item.reason}</dd>
      </div>
    </dl>
  );
}
