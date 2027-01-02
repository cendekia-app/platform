import { formatDateTime, formatRupiah, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { XIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FlowTrail } from "~/components/flow/flow-trail";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";

import type { Correction, DepositHistoryRepository } from "../model/deposit-history";
import { correctionMeta } from "./correction-status";

type Props = {
  unit: string;
  correction: Correction;
  repository: DepositHistoryRepository;
  canCancel: boolean;
  timeZone: TimeZone;
  onChanged: (correction: Correction) => void;
  onClose: () => void;
};

/** One correction: what was wrong, who decides, and how it ended. */
export function CorrectionSheet(props: Props) {
  const { unit, correction, repository, timeZone, onChanged, onClose } = props;
  const [confirming, setConfirming] = useState(false);
  const write = useCashWrite<Correction>(unit, (saved) => {
    setConfirming(false);
    onChanged(saved);
  });
  const meta = correctionMeta[correction.status];
  const own = props.canCancel && correction.requestedByViewer && correction.status === "pending";
  const cancel = () => {
    if (!confirming) {
      setConfirming(true);
      return;
    }
    write.send(
      (headers) => repository.cancelCorrection(correction.id, headers),
      correction.version,
    );
  };
  return (
    <Dialog open onOpenChange={(open) => !open && !write.busy && onClose()}>
      <DialogContent size="lg">
        <DialogHeader>
          <DialogTitle>
            {correction.student
              ? m.approval_correction_title({ student: correction.student })
              : m.approval_correction_untitled()}
          </DialogTitle>
        </DialogHeader>
        <DialogBody className="@container flex flex-col gap-4">
          <Badge tone={meta.tone} className="self-start">
            {meta.label()}
          </Badge>
          <FactGrid items={factsOf(correction, timeZone)} />
          <Paragraph label={m.approvals_fact_reason()} text={correction.reason} />
          {correction.decisionReason && (
            <Paragraph label={m.correction_decision_reason()} text={correction.decisionReason} />
          )}
          <FlowTrail done={meta.label()} next={nextText(correction)} />
          <CashWriteState write={write} />
        </DialogBody>
        {own && (
          <DialogFooter>
            {confirming && (
              <Button variant="ghost" disabled={write.busy} onClick={() => setConfirming(false)}>
                {m.correction_keep()}
              </Button>
            )}
            <Button
              variant={confirming ? "danger" : "secondary"}
              className="sm:ml-auto"
              loading={write.busy && !write.retry}
              onClick={cancel}
            >
              <XIcon aria-hidden />
              {confirming ? m.correction_cancel_confirm() : m.correction_cancel()}
            </Button>
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
  );
}

function Paragraph({ label, text }: { label: string; text: string }) {
  return (
    <div className="text-sm">
      <p className="text-muted-foreground">{label}</p>
      <p className="mt-1">{text}</p>
    </div>
  );
}

function factsOf(item: Correction, timeZone: TimeZone) {
  const at = (iso: string) => formatDateTime(new Date(iso), { timeZone });
  return [
    { label: m.approval_receipt(), value: item.receiptNumber ?? "-" },
    { label: m.deduction_form_class(), value: item.className ?? "-" },
    { label: m.approval_before(), value: formatRupiah(item.before) },
    {
      label: m.approval_after(),
      value: item.after === null ? m.approval_cancel_deposit() : formatRupiah(item.after),
    },
    { label: m.approval_requested_by(), value: item.requester ?? "-" },
    { label: m.approval_requested_at(), value: at(item.requestedAt) },
    ...(item.decidedAt ? [{ label: m.correction_decided_at(), value: at(item.decidedAt) }] : []),
  ];
}

function nextText({ status }: Correction): string {
  if (status === "pending") return m.correction_next_pending();
  if (status === "approved") return m.correction_next_approved();
  return status === "rejected" ? m.correction_next_rejected() : m.correction_next_cancelled();
}
