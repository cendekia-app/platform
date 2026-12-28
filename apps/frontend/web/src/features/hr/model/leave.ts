import type { StaffLeave, StaffLeaveForm } from "@cendekia/api-client/hr";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { ExportTable } from "~/lib/spreadsheet";

import { day } from "./period";

export type LeaveKind = StaffLeaveForm["kind"];
export type LeaveState = StaffLeave["state"];

/** What a person may do with leave besides asking for their own. */
export type LeaveAccess = {
  /** Reads everybody's leave. */
  all: boolean;
  /** Records leave for a colleague. */
  record: boolean;
  /** Decides by themselves; others write down who decided. */
  decide: boolean;
  rules: boolean;
};

export const kindLabel: Record<LeaveKind, () => string> = {
  annual: m.hr_kind_annual,
  sick: m.hr_kind_sick,
  birth: m.hr_kind_birth,
  family: m.hr_kind_family,
  pilgrimage: m.hr_kind_pilgrimage,
  unpaid: m.hr_kind_unpaid,
  other: m.hr_kind_other,
};
export const kinds: LeaveKind[] = [
  "annual",
  "sick",
  "birth",
  "family",
  "pilgrimage",
  "unpaid",
  "other",
];
export const stateLabel: Record<LeaveState, () => string> = {
  requested: m.hr_state_requested,
  approved: m.hr_state_approved,
  declined: m.hr_state_declined,
  revoked: m.hr_state_revoked,
  withdrawn: m.hr_state_withdrawn,
};
export const stateTone: Record<LeaveState, BadgeTone> = {
  requested: "warning",
  approved: "success",
  declined: "danger",
  revoked: "danger",
  withdrawn: "neutral",
};

export const daysText = (days: number) => m.hr_days({ count: formatNumber(days) });

/** Everybody's leave without the reason, which can be about somebody's health. */
export const leaveTable = (items: readonly StaffLeave[]): ExportTable => ({
  header: [
    m.hr_name(),
    m.hr_kind(),
    m.hr_first_day(),
    m.hr_last_day(),
    m.hr_length(),
    m.hr_substitute(),
    m.hr_state(),
  ],
  rows: items.map((one) => [
    one.name,
    kindLabel[one.kind](),
    day(one.startsOn),
    day(one.endsOn),
    one.days,
    one.substitute,
    stateLabel[one.state](),
  ]),
});
