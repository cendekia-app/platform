import type { UnitIdentifierCheckNamespace, UnitSummary } from "@cendekia/api-client/org";

type Numbers = Pick<UnitSummary, "npsn" | "nsm">;

/** The official numbers that were added, corrected or removed, each of which must be checked against its register. */
export function needsCheck(next: Numbers, now: Numbers = {}): UnitIdentifierCheckNamespace[] {
  return (["npsn", "nsm"] as const).filter((key) => (next[key] ?? "") !== (now[key] ?? ""));
}
