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

/** Bills lowered and payments taken back, each asked for by one person and decided by another. */
export function CorrectionsPanel({ unit, can }: { unit: string; can: Access }) {
  const list = useListView<View>("proposed");
  const refresh = useRefresh(unit);
  const again = useRecordAgain();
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
          title:
            list.view === "proposed"
              ? m.fee_corrections_none_proposed()
              : list.view === "awaiting_replacement"
                ? m.fee_again_none()
                : m.fee_corrections_none(),
        }}
      />
      {opened && (
        <DecisionSheet
          title={correctionKinds[opened.kind]()}
          decide={
            can.decideCorrection && opened.status === "proposed"
              ? (key, decision) => decideCorrection(unit, key, opened, decision)
              : undefined
          }
          aside={
            can.pay && opened.replaceReceiptId ? (
              <Button
                className="sm:ml-auto"
                variant="primary"
                onClick={() => again(opened.replaceReceiptId ?? "")}
              >
                {m.fee_again()}
              </Button>
            ) : undefined
          }
          onClose={() => setOpened(undefined)}
          onDecided={() => {
            setOpened(undefined);
            refresh();
          }}
        >
          <Badge
            tone={opened.replaceReceiptId ? "warning" : proposalStates[opened.status].tone}
            className="self-start"
          >
            {opened.replaceReceiptId
              ? m.fee_again_waiting()
              : proposalStates[opened.status].label()}
          </Badge>
          <Facts
            items={[
              ...(opened.amount
                ? [{ label: m.fee_amount(), value: formatRupiah(opened.amount), strong: true }]
                : []),
              ...(opened.studentDisplay
                ? [{ label: m.fee_student(), value: opened.studentDisplay }]
                : []),
              { label: m.fee_target(), value: opened.targetLabel ?? "–" },
              { label: m.fee_correct_reason(), value: reasonWords[opened.reason]() },
              { label: m.fee_evidence(), value: opened.evidenceReference },
              { label: m.fee_proposed_at(), value: formatDate(new Date(opened.createdAt)) },
              ...(opened.decisionReason && opened.status !== "proposed"
                ? [{ label: m.fee_decision(), value: decisionReasons[opened.decisionReason]() }]
                : []),
            ]}
          />
          {opened.status === "proposed" && (
            <p className="text-sm text-muted-foreground">
              {opened.kind === "invoice_credit"
                ? m.fee_correction_effect_credit({ amount: formatRupiah(opened.amount ?? 0) })
                : opened.kind === "contribution_reversal"
                  ? null
                  : recordedAgain.includes(opened.reason)
                    ? m.fee_correction_effect_again()
                    : m.fee_correction_effect_reversal()}
            </p>
          )}
        </DecisionSheet>
      )}
    </>
  );
}
