import type { HealthVisits } from "@cendekia/api-client/boarding";

/** Pupils whose last visit that counts tells them to rest today. The list is newest first. */
export function restingNow({ items, today }: Pick<HealthVisits, "items" | "today">): number {
  const last = new Map<string, HealthVisits["items"][number]>();
  for (const visit of items)
    if (!visit.voidReason && !last.has(visit.studentId)) last.set(visit.studentId, visit);
  return [...last.values()].filter(({ restUntil }) => restUntil && restUntil >= today).length;
}
