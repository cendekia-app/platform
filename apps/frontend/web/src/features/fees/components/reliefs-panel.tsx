import type { FeeRelief } from "@cendekia/api-client/finance";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { DataColumn } from "@cendekia/ui/components/data-list";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Facts, type Fact } from "~/components/display/fact-list";

import { activePlans, decideRelief, reliefs } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { periodText } from "../model/periods";
import {
  decisionReasons,
  reliefReasons,
  reliefStates,
  reliefTerms,
  stopReasons,
} from "../model/words";
import { DecisionSheet } from "./decision-sheet";
import { FeeList, useListView, useRefresh } from "./fee-list";
import { ReliefForm } from "./relief-form";
import { StopReliefSheet } from "./stop-relief-sheet";

type View = FeeRelief["status"];
const views: View[] = ["approved", "proposed", "partially_revoked", "revoked", "rejected"];
const columns: DataColumn[] = [
  { label: m.fee_student(), main: true },
  { label: m.fee_relief_reason(), width: "w-52", hide: "@3xl" },
  { label: m.fee_period(), width: "w-56", hide: "@2xl" },
  { label: m.fee_relief_amount(), width: "w-28", align: "right", strong: true },
];
const rangeText = ({ fromOccurrence: from, throughOccurrence: through }: FeeRelief) =>
  from === through
    ? periodText(from)
    : m.fee_relief_range({ from: periodText(from), through: periodText(through) });
const waits = ({ status, revocationStatus }: FeeRelief) =>
  status === "proposed" || revocationStatus === "proposed";
const stoppable = ({ status, revocationStatus }: FeeRelief) =>
  status === "approved" && revocationStatus !== "proposed";
const emptyText = (view: View, propose: boolean) => ({
  title:
    view === "proposed"
      ? m.fee_relief_none_proposed()
      : view === "approved"
        ? m.fee_relief_none_approved()
        : m.fee_relief_none_all(),
  description: propose ? m.fee_relief_none_next() : undefined,
});

/** Discounts and waivers for named children, proposed by the treasurer and decided by the principal. */
export function ReliefsPanel({ unit, can }: { unit: string; can: Access }) {
  const list = useListView<View>(can.decideRelief ? "proposed" : "approved");
  const refresh = useRefresh(unit);
  const [adding, setAdding] = useState(false);
  const [opened, setOpened] = useState<FeeRelief>();
  const [stopping, setStopping] = useState<FeeRelief>();
  const plans = useQuery({
    queryKey: ["fees", unit, "active-plans"],
    queryFn: () => activePlans(unit),
    gcTime: 0,
  });
  const planOf = (id: string) => plans.data?.find((plan) => plan.id === id);
  const close = () => {
    setAdding(false);
    setStopping(undefined);
    setOpened(undefined);
  };
  const saved = () => {
    close();
    refresh();
  };
  const stoppingPlan = stopping && planOf(stopping.feePlanId);
  return (
    <>
      <FeeList<FeeRelief, View>
        name="reliefs"
        unit={unit}
        list={list}
        load={(status, cursor) => reliefs(unit, status, cursor)}
        viewLabel={m.fee_status()}
        views={[]}
        filters={
          <Select
            aria-label={m.fee_status()}
            className="w-52"
            value={list.view}
            onValueChange={(value) => list.show(value as View)}
            options={views.map((value) => ({ value, label: reliefStates[value].label() }))}
          />
        }
        actions={
          can.propose && (
            <Button variant="primary" onClick={() => setAdding(true)}>
              <PlusIcon aria-hidden />
              {m.fee_relief_new()}
            </Button>
          )
        }
        columns={columns}
        row={(row) => ({
          key: row.id,
          onClick: () => setOpened(row),
          cells: [
            <span key="who" className="flex min-w-0 flex-col gap-0.5">
              <span className="truncate">{row.studentDisplay}</span>
              <span className="truncate text-xs font-normal text-muted-foreground">
                {row.revocationStatus === "proposed"
                  ? m.fee_relief_stop_waiting()
                  : (planOf(row.feePlanId)?.title ?? reliefReasons[row.reason]())}
              </span>
            </span>,
            reliefReasons[row.reason](),
            rangeText(row),
            reliefTerms(row.terms),
          ],
        })}
        empty={emptyText(list.view, can.propose)}
      />
      {adding && <ReliefForm unit={unit} onSent={saved} onClose={close} />}
      {stopping && stoppingPlan && (
        <StopReliefSheet
          unit={unit}
          relief={stopping}
          plan={stoppingPlan}
          onSent={saved}
          onClose={close}
        />
      )}
      {opened && (
        <DecisionSheet
          title={opened.studentDisplay ?? m.nav_relief()}
          decide={
            can.decideRelief && waits(opened)
              ? (key, decision) => decideRelief(unit, key, opened, decision)
              : undefined
          }
          onDecided={saved}
          onClose={close}
          aside={
            can.propose &&
            stoppable(opened) &&
            planOf(opened.feePlanId) && (
              <Button
                variant="ghost"
                onClick={() => {
                  setStopping(opened);
                  setOpened(undefined);
                }}
              >
                {m.fee_relief_stop()}
              </Button>
            )
          }
        >
          <ReliefFacts relief={opened} plan={planOf(opened.feePlanId)?.title} />
        </DecisionSheet>
      )}
    </>
  );
}

function ReliefFacts({ relief, plan }: { relief: FeeRelief; plan: string | undefined }) {
  const state = reliefStates[relief.status];
  const stop: Fact[] = relief.revokedFromOccurrence
    ? [
        { label: m.fee_relief_stop_from(), value: periodText(relief.revokedFromOccurrence) },
        ...(relief.revocationReason
          ? [{ label: m.fee_relief_stop_reason(), value: stopReasons[relief.revocationReason]() }]
          : []),
        ...(relief.revocationEvidenceReference
          ? [{ label: m.fee_evidence(), value: relief.revocationEvidenceReference }]
          : []),
      ]
    : [];
  return (
    <>
      <div className="flex flex-wrap gap-2">
        <Badge tone={state.tone}>{state.label()}</Badge>
        {relief.revocationStatus === "proposed" && (
          <Badge tone="warning">{m.fee_relief_stop_waiting()}</Badge>
        )}
      </div>
      <Facts
        items={[
          { label: m.fee_relief_amount(), value: reliefTerms(relief.terms), strong: true },
          ...(plan ? [{ label: m.fee_relief_plan(), value: plan }] : []),
          { label: m.fee_period(), value: rangeText(relief) },
          { label: m.fee_relief_reason(), value: reliefReasons[relief.reason]() },
          { label: m.fee_evidence(), value: relief.evidenceReference },
          { label: m.fee_proposed_at(), value: formatDate(new Date(relief.createdAt)) },
          ...(relief.decisionReason
            ? [{ label: m.fee_decision(), value: decisionReasons[relief.decisionReason]() }]
            : []),
        ]}
      />
      {stop.length > 0 && (
        <section className="flex flex-col gap-1">
          <h3 className="text-sm font-semibold">{m.fee_relief_stop_title()}</h3>
          <Facts items={stop} />
        </section>
      )}
    </>
  );
}
