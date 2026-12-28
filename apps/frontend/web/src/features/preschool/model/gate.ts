import type { ClassGate, Collector, GatePupil, PickupForm } from "@cendekia/api-client/preschool";

export type GateState = "here" | "waiting" | "gone";

/** A child who left without an arrival on record has left all the same. */
export const gateState = ({ arrival, pickup }: GatePupil): GateState =>
  pickup ? "gone" : arrival ? "here" : "waiting";

/** Whoever still has to be handed over comes first; the names keep their order. */
const order: GateState[] = ["here", "waiting", "gone"];
export const atSchoolFirst = (pupils: readonly GatePupil[]) =>
  order.flatMap((state) => pupils.filter((pupil) => gateState(pupil) === state));

export function gateCounts({ pupils }: Pick<ClassGate, "pupils">) {
  const counts: Record<GateState, number> = { here: 0, waiting: 0, gone: 0 };
  for (const pupil of pupils) counts[gateState(pupil)] += 1;
  return counts;
}

/** The value of a collector in a list of choices. */
export const collectorKey = ({ guardianId, permitId }: Collector) => guardianId ?? permitId ?? "";

export const pickupBy = (
  child: string,
  { guardianId, permitId }: Collector,
  identityChecked: boolean,
): PickupForm => ({
  studentId: child,
  identityChecked,
  ...(guardianId ? { guardianId } : { permitId }),
});
