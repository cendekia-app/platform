import type { PlanPupil, PupilAccommodations, StudentPlan } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export type Standing = "review" | "returned" | "shared" | "draft" | "used";

/** The order in which a support teacher needs them. */
const order: readonly Standing[] = ["review", "returned", "shared", "draft", "used"];

export const standings: Record<Standing, { name: () => string; tone: BadgeTone }> = {
  review: { name: m.inc_state_review, tone: "warning" },
  returned: { name: m.inc_state_returned, tone: "warning" },
  shared: { name: m.inc_state_shared, tone: "info" },
  draft: { name: m.inc_state_draft, tone: "neutral" },
  used: { name: m.inc_state_used, tone: "success" },
};

/** What asks for work on a pupil's plans now, or undefined for a pupil without one. */
export function standingOf({ making, review, reviewDue }: PlanPupil): Standing | undefined {
  if (making) return making;
  if (reviewDue) return "review";
  return review ? "used" : undefined;
}

export type Planned = PlanPupil & { standing: Standing };

/** The pupils who have a plan, those who need work first. The server sorts by name. */
export const plannedOf = (pupils: readonly PlanPupil[]): Planned[] =>
  pupils
    .flatMap((pupil) => {
      const standing = standingOf(pupil);
      return standing ? [{ ...pupil, standing }] : [];
    })
    .toSorted((a, b) => order.indexOf(a.standing) - order.indexOf(b.standing));

export function planStanding(plan: StudentPlan): Standing {
  if (plan.state === "agreed") return plan.reviewDue ? "review" : "used";
  if (plan.state === "draft" && plan.answerNote) return "returned";
  return plan.state === "shared" ? "shared" : "draft";
}

/** A pupil's plans by what one does with them. */
export const sorted = (plans: readonly StudentPlan[]) => ({
  making: plans.find(({ state }) => state === "draft" || state === "shared"),
  used: plans.find(({ state }) => state === "agreed"),
  ended: plans.filter(({ state }) => state === "ended"),
});

/** The pupils of every class, in the order the server sent them. */
export const byClass = (items: readonly PupilAccommodations[]) => [
  ...Map.groupBy(items, ({ className }) => className),
];
