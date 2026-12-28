import { m } from "@cendekia/i18n/messages";

import { WaitingWork, type WaitingTopic } from "~/components/common/waiting-work";

import { arrearBatches, corrections, handovers, plans, reliefs } from "../hooks/fees-api";
import type { Access } from "../model/access";

/** Fee proposals are decided on their own pages, next to the records they change; this says how many wait on each. */
export function FeeDecisions({ unit, can }: { unit: string; can: Access }) {
  const topics: WaitingTopic[] = [
    {
      key: "plans",
      shown: can.publishPlan,
      label: m.nav_fee_types,
      to: "/billing/fees",
      load: (id) => plans(id, "draft"),
    },
    {
      key: "reliefs",
      shown: can.decideRelief,
      label: m.nav_relief,
      to: "/billing/relief",
      load: (id) => reliefs(id, "proposed"),
    },
    {
      key: "corrections",
      shown: can.decideCorrection,
      label: m.fee_corrections,
      to: "/billing/payments",
      tab: "corrections",
      load: (id) => corrections(id, "proposed"),
    },
    {
      key: "opening",
      shown: can.decideArrears,
      label: m.fee_kind_opening_arrear,
      to: "/billing/receivables",
      tab: "opening",
      load: (id) => arrearBatches(id, "proposed"),
    },
    {
      key: "counts",
      shown: can.count,
      label: m.nav_fee_cash,
      waiting: m.waiting_to_count,
      to: "/billing/cash",
      load: (id) => handovers(id, "open"),
    },
    {
      key: "handovers",
      shown: can.resolve,
      label: m.nav_fee_cash,
      to: "/billing/cash",
      load: (id) => handovers(id, "disputed"),
    },
  ];
  return (
    <WaitingWork
      unit={unit}
      title={m.fee_decisions()}
      failed={m.fee_decisions_failed()}
      topics={topics}
      queryKey={["fees", unit, "decisions"]}
    />
  );
}
