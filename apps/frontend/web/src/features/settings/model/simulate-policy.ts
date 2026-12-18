import type { Policy } from "./settings-repository";

export type Action =
  | { kind: "approve" }
  | { kind: "reject" }
  | { kind: "propose" | "edit"; change: string; reason: string };
export type Mode = "operator" | "principal" | "reader";

/** A simulation never replaces a value in force with a future or undecided one. */
export function simulatePolicy(policy: Policy, mode: Mode, action: Action): Policy {
  if (policy.locked || policy.scheduled || mode === "reader") return policy;
  if (action.kind === "approve" || action.kind === "reject") {
    if (!policy.pending || mode !== "principal") return policy;
    const { pending, ...current } = policy;
    return action.kind === "approve" ? { ...current, scheduled: pending } : current;
  }
  if (policy.pending || (action.kind === "edit") !== (mode === "principal")) return policy;
  return action.kind === "edit"
    ? { ...policy, scheduled: action.change, reason: action.reason }
    : { ...policy, pending: action.change, reason: action.reason };
}
