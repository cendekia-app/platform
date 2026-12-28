import type { RegionalCheck } from "@cendekia/api-client/finance";

export function regionalStatus(
  check: Pick<RegionalCheck, "outcome" | "checkedOn" | "reviewBy">,
  today: string,
) {
  if (today >= check.reviewBy) return "expired";
  if (today < check.checkedOn) return "future";
  return check.outcome;
}
