import type { Agreement } from "@cendekia/api-client/entitlement";

/** Days before the end when the team should talk to the foundation about renewing. */
const renewalDays = 60;

export type AgreementState = "upcoming" | "active" | "ending" | "ended";

const day = 86_400_000;

/** Whole days from one ISO date to another; negative when the second has passed. */
export const daysBetween = (from: string, to: string) =>
  Math.round((Date.parse(to) - Date.parse(from)) / day);

/** Where an agreement stands on a day; its last day still counts. */
export function agreementState(
  { startsOn, endsOn }: Pick<Agreement, "startsOn" | "endsOn">,
  today: string,
): AgreementState {
  if (endsOn < today) return "ended";
  if (startsOn > today) return "upcoming";
  return daysBetween(today, endsOn) <= renewalDays ? "ending" : "active";
}

/** The agreement that speaks for a foundation today: the running one, else the next, else the latest that ended. */
export function currentAgreement<T extends Pick<Agreement, "startsOn" | "endsOn">>(
  agreements: T[],
  today: string,
): T | undefined {
  const order: Record<AgreementState, number> = { active: 0, ending: 0, upcoming: 1, ended: 2 };
  return agreements.toSorted(
    (a, b) =>
      order[agreementState(a, today)] - order[agreementState(b, today)] ||
      b.endsOn.localeCompare(a.endsOn),
  )[0];
}
