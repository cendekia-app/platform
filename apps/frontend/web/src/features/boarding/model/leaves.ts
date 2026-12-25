import type { ResidentLeave } from "@cendekia/api-client/boarding";

export type LeaveGroup = "late" | "outside" | "asked" | "approved" | "ended";

/** What needs somebody first: a pupil who is late, who is outside, what waits (0063 UX-001). */
const order: readonly LeaveGroup[] = ["late", "outside", "asked", "approved", "ended"];

function groupOf({ state, late }: ResidentLeave): LeaveGroup {
  if (state === "outside") return late ? "late" : "outside";
  return state === "asked" || state === "approved" ? state : "ended";
}

/**
 * The groups that hold somebody. Open leaves come by when they end, ended ones stay newest first. A holiday has a page of
 * its own, so its hundreds of pupils do not bury the few who are out on a leave.
 */
export function groupLeaves(leaves: readonly ResidentLeave[]) {
  const groups = Map.groupBy(
    leaves.filter(({ holidayId }) => !holidayId),
    groupOf,
  );
  return order.flatMap((group) => {
    const items = groups.get(group);
    if (!items) return [];
    return [
      {
        group,
        items:
          group === "ended"
            ? items
            : items.toSorted((a, b) => Date.parse(a.dueAt) - Date.parse(b.dueAt)),
      },
    ];
  });
}

/** Whether an approved leave has begun, so the pupil may go today. */
export const mayGo = ({ state, begins }: ResidentLeave, today: string) =>
  state === "approved" && begins <= today;
