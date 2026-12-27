import type { UnitEntitlement } from "@cendekia/api-client/entitlement";

import type { Subscription } from "./billing-repository";

const day = 86_400_000;
const daysBetween = (from: string, to: string) => (Date.parse(to) - Date.parse(from)) / day;

/** Days left in the agreement, its last day included in the period, and how much of it has passed. */
export function periodOf({ startsOn, endsOn }: Subscription["agreement"], today: string) {
  const length = Math.max(1, daysBetween(startsOn, endsOn));
  const left = Math.max(0, daysBetween(today, endsOn));
  return { left, passed: Math.min(100, Math.max(0, (1 - left / length) * 100)) };
}

/** The student count against the quota; null until the first count, so nobody reads "0 siswa". */
export function quotaOf({ quota, agreement }: Pick<Subscription, "quota" | "agreement">) {
  const countedAt = quota.countedAt ?? agreement.countedAt;
  if (!countedAt) return null;
  const count = quota.activeCount ?? agreement.activeCount;
  return {
    count,
    countedAt,
    left: Math.max(0, quota.limit - count),
    over: Math.max(0, count - quota.limit),
    used: Math.min(100, (count / quota.limit) * 100),
  };
}

const order = { active: 0, read_only: 1, not_active: 2 } as const;

/** What the unit can use first, then the rest, each group by name. */
export const byState = (modules: readonly UnitEntitlement[]) =>
  modules.toSorted(
    (a, b) => order[a.state] - order[b.state] || a.title.localeCompare(b.title, "id"),
  );
