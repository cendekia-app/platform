import type { FeeCorrection } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { useState } from "react";

import { Facts } from "~/components/display/fact-list";

import { corrections, decideCorrection } from "../hooks/fees-api";
import { useRecordAgain } from "../hooks/use-record-again";
import type { Access } from "../model/access";
import {
  correctionKinds,
  decisionReasons,
  proposalStates,
  reasonWords,
  recordedAgain,
} from "../model/words";
import { DecisionSheet } from "./decision-sheet";
import { FeeList, useListView, useRefresh } from "./fee-list";

type View = FeeCorrection["status"] | "awaiting_replacement";
const columns: DataColumn[] = [
  { label: m.fee_target(), main: true },
  { label: m.fee_corrections(), width: "w-48", hide: "@2xl" },
  { label: m.fee_proposed_at(), width: "w-28", hide: "@xl" },
  { label: m.fee_amount(), width: "w-28", align: "right", strong: true },
];

const none: Partial<Record<View, () => string>> = {
  proposed: m.fee_corrections_none_proposed,
  awaiting_replacement: m.fee_again_none,
};

/** Bills lowered and payments taken back, each asked for by one person and decided by another. */
export function CorrectionsPanel({ unit, can }: { unit: string; can: Access }) {
  const list = useListView<View>("proposed");
  const refresh = useRefresh(unit);
  const [opened, setOpened] = useState<FeeCorrection>();
  return (
    <>
      <FeeList<FeeCorrection, View>
        name="corrections"
        unit={unit}
        list={list}
        load={(status, cursor) => corrections(unit, status, cursor)}
        viewLabel={m.fee_status()}
        views={(["proposed", "awaiting_replacement", "approved", "rejected"] as const).map(
          (value) => ({
            value,
            label:
              value === "awaiting_replacement"
                ? m.fee_again_waiting()
                : proposalStates[value].label(),
          }),
        )}
        columns={columns}
        row={(row) => ({
          key: row.id,
          onClick: () => setOpened(row),
          cells: [
            <span key="target" className="flex min-w-0 flex-col gap-0.5">
              <span className="truncate">{row.studentDisplay ?? row.targetLabel}</span>
              <span className="truncate text-xs font-normal text-muted-foreground">
                {row.studentDisplay ? row.targetLabel : correctionKinds[row.kind]()}
              </span>
            </span>,
            correctionKinds[row.kind](),
            formatDate(new Date(row.createdAt), { month: "short" }),
            row.amount ? formatRupiah(row.amount) : "–",
          ],
        })}
        empty={{
          title: (none[list.view] ?? m.fee_corrections_none)(),
        }}
      />
      {opened && (
        <CorrectionSheet
          unit={unit}
          correction={opened}
          can={can}
          onClose={() => setOpened(undefined)}
          onDecided={() => {
            setOpened(undefined);
            refresh();
          }}
        />
      )}
    </>
  );
}

/** What approving the correction does. */
function effectOf(correction: FeeCorrection) {
  if (correction.kind === "contribution_reversal") return null;
  if (correction.kind === "invoice_credit")
    return m.fee_correction_effect_credit({ amount: formatRupiah(correction.amount ?? 0) });
  return recordedAgain.includes(correction.reason)
    ? m.fee_correction_effect_again()
    : m.fee_correction_effect_reversal();
}

function CorrectionSheet({
  unit,
  correction,
  can,
  onClose,
  onDecided,
}: {
  unit: string;
  correction: FeeCorrection;
  can: Access;
  onClose: () => void;
  onDecided: () => void;
}) {
  const again = useRecordAgain();
  return (
    <DecisionSheet
      title={correctionKinds[correction.kind]()}
      decide={
        can.decideCorrection && correction.status === "proposed"
          ? (key, decision) => decideCorrection(unit, key, correction, decision)
          : undefined
      }
      aside={
        can.pay && correction.replaceReceiptId ? (
          <Button
            className="sm:ml-auto"
            variant="primary"
            onClick={() => again(correction.replaceReceiptId ?? "")}
          >
            {m.fee_again()}
          </Button>
        ) : undefined
      }
      onClose={onClose}
      onDecided={onDecided}
    >
      <Badge
        tone={correction.replaceReceiptId ? "warning" : proposalStates[correction.status].tone}
        className="self-start"
      >
        {correction.replaceReceiptId
          ? m.fee_again_waiting()
          : proposalStates[correction.status].label()}
      </Badge>
      <Facts
        items={[
          ...(correction.amount
            ? [{ label: m.fee_amount(), value: formatRupiah(correction.amount), strong: true }]
            : []),
          ...(correction.studentDisplay
            ? [{ label: m.fee_student(), value: correction.studentDisplay }]
            : []),
          { label: m.fee_target(), value: correction.targetLabel ?? "–" },
          { label: m.fee_correct_reason(), value: reasonWords[correction.reason]() },
          { label: m.fee_evidence(), value: correction.evidenceReference },
          { label: m.fee_proposed_at(), value: formatDate(new Date(correction.createdAt)) },
          ...(correction.decisionReason && correction.status !== "proposed"
            ? [{ label: m.fee_decision(), value: decisionReasons[correction.decisionReason]() }]
            : []),
        ]}
      />
      {correction.status === "proposed" && (
        <p className="text-sm text-muted-foreground">{effectOf(correction)}</p>
      )}
    </DecisionSheet>
  );
}
