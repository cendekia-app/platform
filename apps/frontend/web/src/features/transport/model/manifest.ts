import type { FeeBillSelection } from "@cendekia/api-client/finance";
import type { RiderGroup, RiderMark, Riding, ShuttleRoute } from "@cendekia/api-client/transport";
import { z } from "zod";

export const pendingMark = z.strictObject({
  key: z.uuid(),
  trip: z.uuid(),
  version: z.int().positive(),
  mark: z.strictObject({
    studentId: z.uuid(),
    observed: z.iso.datetime(),
    event: z.enum(["board", "alight", "absent", "reset"]),
  }),
});
export type PendingMark = z.infer<typeof pendingMark>;

// A refresh can overtake a reply. Only extend the refreshed list when it reflects
// the queued changes already covered by its version.
function matchesRefresh(route: ShuttleRoute, pending: readonly PendingMark[]) {
  const previous = new Map<string, RiderMark>();
  for (const p of pending) {
    if (p.version >= route.version) break;
    if (p.trip !== route.trip?.id) return false;
    previous.set(p.mark.studentId, p.mark);
  }
  for (const [id, mark] of previous) {
    const rider = route.trip?.roll.find((p) => p.studentId === id);
    if (!rider || !recorded(rider, mark)) return false;
  }
  return true;
}

function recorded(rider: Riding, mark: RiderMark) {
  if (mark.event === "reset") return status(rider) === "waiting";
  if (mark.event === "absent") return rider.absent;
  const at = mark.event === "board" ? rider.aboard : rider.alighted;
  return at && Date.parse(at) === Date.parse(mark.observed);
}

export function project(route: ShuttleRoute, pending: readonly PendingMark[]): ShuttleRoute {
  if (!matchesRefresh(route, pending)) return route;
  let current = route;
  for (const { trip, version, mark } of pending) {
    if (
      !current.trip ||
      current.trip.finished ||
      current.trip.id !== trip ||
      version !== current.version
    )
      continue;
    const roll = current.trip.roll.map((p): Riding => {
      if (p.studentId !== mark.studentId) return p;
      if (mark.event === "alight") return { ...p, alighted: mark.observed };
      if (mark.event === "board") return { ...p, aboard: mark.observed };
      return { studentId: p.studentId, absent: mark.event === "absent" };
    });
    current = {
      id: current.id,
      plan: current.plan,
      version: version + 1,
      trip: { ...current.trip, roll },
    };
  }
  return current;
}

export function status(p: Riding) {
  if (p.absent) return "absent";
  if (p.alighted) return "alighted";
  return p.aboard ? "aboard" : "waiting";
}
export function remaining(roll: Riding[]) {
  const aboard = roll.filter((p) => status(p) === "aboard").length;
  const waiting = roll.filter((p) => status(p) === "waiting").length;
  return { aboard, waiting, clear: !aboard && !waiting };
}

// A membership change can leave both the route version and the rider count intact.
export function billingRoster(group: RiderGroup) {
  return JSON.stringify([group.id, group.version, group.pupils.map((p) => p.id).toSorted()]);
}

export function forBilling(group: RiderGroup, feePlanId: string): FeeBillSelection {
  return {
    feePlanId,
    occurrence: "once",
    scopeMode: "students",
    studentIds: group.pupils.map((p) => p.id),
  };
}
