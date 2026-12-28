import type { FeeOpeningBatch } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { Facts } from "~/components/display/fact-list";

import { arrearBatches, decideArrears } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { dayText } from "../model/periods";
import { decisionReasons, proposalStates } from "../model/words";
import { ArrearsForm } from "./arrears-form";
import { DecisionSheet } from "./decision-sheet";
import { FeeList, useListView, useRefresh } from "./fee-list";

type View = FeeOpeningBatch["status"];
const views: View[] = ["proposed", "approved", "rejected"];
const columns: DataColumn[] = [
  { label: m.fee_evidence(), main: true },
  { label: m.fee_arrear_cutoff(), width: "w-56", hide: "@2xl" },
  { label: m.fee_arrear_total(), width: "w-36", align: "right", strong: true },
];

/** Unpaid bills from the school's old books, proposed together by the treasurer and decided by the principal. */
export function ArrearsPanel({ unit, can }: { unit: string; can: Access }) {
  const list = useListView<View>("proposed");
  const refresh = useRefresh(unit);
  const [adding, setAdding] = useState(false);
  const [opened, setOpened] = useState<FeeOpeningBatch>();
  const close = () => {
    setAdding(false);
    setOpened(undefined);
  };
  const saved = () => {
    close();
    refresh();
  };
  return (
    <>
      <FeeList<FeeOpeningBatch, View>
        name="opening-arrears"
        unit={unit}
        list={list}
        load={(status, cursor) => arrearBatches(unit, status, cursor)}
        viewLabel={m.fee_status()}
        views={[]}
        filters={
          <Select
            aria-label={m.fee_status()}
            className="w-52"
            value={list.view}
            onValueChange={(value) => list.show(value as View)}
            options={views.map((value) => ({ value, label: proposalStates[value].label() }))}
          />
        }
        actions={
          can.proposeArrears && (
            <Button variant="primary" onClick={() => setAdding(true)}>
              <PlusIcon aria-hidden />
              {m.fee_arrear_new()}
            </Button>
          )
        }
        columns={columns}
        row={(row) => ({
          key: row.id,
          onClick: () => setOpened(row),
          cells: [
            <span key="what" className="flex min-w-0 flex-col gap-0.5">
              <span className="truncate">{row.evidenceReference}</span>
              <span className="truncate text-xs font-normal text-muted-foreground">
                {m.fee_arrear_batch({ count: row.rowCount })}
              </span>
            </span>,
            dayText(row.cutoffOn),
            formatRupiah(row.totalAmount),
          ],
        })}
        empty={{
          title: m.fee_arrear_none(),
          description: can.proposeArrears ? m.fee_arrear_none_next() : undefined,
        }}
      />
      {adding && <ArrearsForm unit={unit} onSent={saved} onClose={close} />}
      {opened && (
        <DecisionSheet
          title={m.fee_kind_opening_arrear()}
          decide={
            can.decideArrears && opened.status === "proposed"
              ? (key, decision) => decideArrears(unit, key, opened, decision)
              : undefined
          }
          onDecided={saved}
          onClose={close}
        >
          <BatchFacts batch={opened} />
        </DecisionSheet>
      )}
    </>
  );
}

function BatchFacts({ batch }: { batch: FeeOpeningBatch }) {
  const state = proposalStates[batch.status];
  return (
    <>
      <div>
        <Badge tone={state.tone}>{state.label()}</Badge>
      </div>
      <Facts
        items={[
          { label: m.fee_arrear_total(), value: formatRupiah(batch.totalAmount), strong: true },
          { label: m.fee_arrear_cutoff(), value: dayText(batch.cutoffOn) },
          { label: m.fee_evidence(), value: batch.evidenceReference },
          { label: m.fee_proposed_at(), value: formatDate(new Date(batch.createdAt)) },
          ...(batch.postedOn
            ? [{ label: m.fee_arrear_posted(), value: dayText(batch.postedOn) }]
            : []),
          ...(batch.decisionReason
            ? [{ label: m.fee_decision(), value: decisionReasons[batch.decisionReason]() }]
            : []),
        ]}
      />
      <section className="flex flex-col gap-1">
        <h3 className="text-sm font-semibold">
          {m.fee_arrear_batch({ count: batch.rows.length })}
        </h3>
        <ul className="divide-y text-sm">
          {/* A row has no id, and without its name two can look the same; the list never changes order. */}
          {Object.entries(batch.rows).map(([place, row]) => (
            <li key={place} className="flex items-center justify-between gap-3 py-2.5">
              <span className="flex min-w-0 flex-col gap-0.5">
                <span className="truncate font-medium">{row.studentDisplay ?? "–"}</span>
                <span className="text-xs text-muted-foreground">
                  {row.label}, {dayText(row.originalDueOn)}
                </span>
              </span>
              <span className="shrink-0 font-medium tabular">{formatRupiah(row.amount)}</span>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}
