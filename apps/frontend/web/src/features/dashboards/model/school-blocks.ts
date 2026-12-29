import type { PagePath } from "~/lib/page-path";

import type { BlockModule } from "./dashboard-repository";

/** The module each block of the principal's overview reads (catalogue sections), and the page it opens. */
export const SCHOOL_BLOCKS = {
  attendance: { module: "attendance", route: "/attendance/students" },
  billing: { module: "finance", part: "fees", route: "/billing/receivables" },
  reportCards: { module: "grading", route: "/assessment/report-cards" },
  staff: { module: "hr", route: "/hris/leave" },
  admissions: { module: "admission", route: "/admissions/waves" },
  savings: { module: "finance", part: "savings", route: "/savings/accounts" },
  bos: { module: "quality", route: "/quality/bku" },
} as const satisfies Record<string, BlockModule & { route: PagePath }>;

type SchoolBlock = keyof typeof SCHOOL_BLOCKS;

/** Whether the scope has bought what a block reads; the route passes the shell's entitlement check. */
export type IsOn = (ref: BlockModule) => boolean;

/** The KPI cards in the prototype's order, keeping the first four the school has bought. */
export type StatBlock = Exclude<SchoolBlock, "bos">;

const STAT_ORDER: readonly StatBlock[] = [
  "attendance",
  "billing",
  "reportCards",
  "staff",
  "admissions",
  "savings",
];

export const shownStats = (isOn: IsOn) =>
  STAT_ORDER.filter((b) => isOn(SCHOOL_BLOCKS[b])).slice(0, 4);
