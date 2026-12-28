import type { ChildLeave } from "@cendekia/api-client/boarding";

/** What was last said or done about a holiday; the newest leave comes first and a replaced one is cancelled. */
export const pickupOf = (holiday: string, leaves: readonly ChildLeave[]) =>
  leaves.find(({ holidayId, state }) => holidayId === holiday && state !== "cancelled");

/** The leaves that stand on their own: who fetches the child for a holiday is told with that holiday. */
export const ordinary = (leaves: readonly ChildLeave[]) =>
  leaves.filter(({ holidayId }) => !holidayId);
