import type { RolloverCheck } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";

const words = {
  undecided: m.roll_check_undecided,
  class_invalid: m.roll_check_class_invalid,
  teacher_invalid: m.roll_check_teacher_invalid,
  over_capacity: m.roll_check_over_capacity,
  graduates_savings: m.roll_check_graduates_savings,
  unpaid_fees: m.roll_check_unpaid_fees,
  reports_unpublished: m.roll_check_reports_unpublished,
} satisfies Record<RolloverCheck["code"], (input: { n: number }) => string>;

export const checkText = ({ code, count }: RolloverCheck) => words[code]({ n: count });

export const blocked = (checks: readonly RolloverCheck[]) =>
  checks.some(({ severity }) => severity === "blocker");
