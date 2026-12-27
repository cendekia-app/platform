import { m } from "@cendekia/i18n/messages";

import type { WaitingTopic } from "~/components/common/waiting-work";

import type { Access } from "../model/access";
import { arrearBatches, corrections, handovers, plans, reliefs } from "./fees-api";

/** Fee proposals are decided on their own pages, next to the records they change; each says how many wait there. */
export const feeTopics = (can: Access): WaitingTopic[] => [
  {
    key: ["fees", "plans"],
    shown: can.publishPlan,
    label: m.nav_fee_types,
    to: "/billing/fees",
    load: (unit) => plans(unit, "draft"),
  },
  {
    key: ["fees", "reliefs"],
    shown: can.decideRelief,
    label: m.nav_relief,
    to: "/billing/relief",
    load: (unit) => reliefs(unit, "proposed"),
  },
  {
    key: ["fees", "corrections"],
    shown: can.decideCorrection,
    label: m.fee_corrections,
    to: "/billing/payments",
    tab: "corrections",
    load: (unit) => corrections(unit, "proposed"),
  },
  {
    key: ["fees", "again"],
    shown: can.pay && can.corrections,
    label: m.fee_corrections,
    waiting: m.waiting_to_record_again,
    to: "/billing/payments",
    tab: "corrections",
    load: (unit) => corrections(unit, "awaiting_replacement"),
  },
  {
    key: ["fees", "opening"],
    shown: can.decideArrears,
    label: m.fee_kind_opening_arrear,
    to: "/billing/receivables",
    tab: "opening",
    load: (unit) => arrearBatches(unit, "proposed"),
  },
  {
    key: ["fees", "counts"],
    shown: can.count,
    label: m.nav_fee_cash,
    waiting: m.waiting_to_count,
    to: "/billing/cash",
    load: (unit) => handovers(unit, "open"),
  },
  {
    key: ["fees", "handovers"],
    shown: can.resolve,
    label: m.nav_fee_cash,
    to: "/billing/cash",
    load: (unit) => handovers(unit, "disputed"),
  },
];
