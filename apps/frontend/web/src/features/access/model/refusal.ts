import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

import { errorMessage } from "~/api/errors";

/** Why a change to a membership was refused, in words for the person. `reload` means the list is stale. */
export type MembershipRefusal = {
  kind: "same-person" | "last-operator" | "not-grantable" | "revoked" | "changed" | "other";
  title: string;
  hint: string | null;
  reload: boolean;
};

const code = (error: ApiError) => error.type?.split("/problems/")[1] ?? null;

/**
 * Reads a failed change (spec 0005 FR-013 to FR-015, UX-005, AC-010). The titles are the spec's copy; a refusal
 * the page does not know keeps the server's own title.
 */
export function membershipRefusal(error: unknown): MembershipRefusal {
  if (error instanceof ApiError) {
    const problem = code(error);
    if (problem === "same-person-refused")
      return {
        kind: "same-person",
        title: m.access_refuse_same_person(),
        hint: m.access_refuse_same_person_hint(),
        reload: false,
      };
    if (problem === "last-operator")
      return {
        kind: "last-operator",
        title: m.access_refuse_last_operator(),
        hint: m.access_refuse_last_operator_hint(),
        reload: false,
      };
    if (problem === "role-not-grantable")
      return {
        kind: "not-grantable",
        title: m.access_refuse_not_grantable(),
        hint: m.access_refuse_not_grantable_hint(),
        reload: false,
      };
    if (problem === "membership-revoked")
      return {
        kind: "revoked",
        title: m.access_refuse_revoked(),
        hint: m.access_refuse_reloaded_hint(),
        reload: true,
      };
    if (error.status === 412 || problem === "version-conflict")
      return {
        kind: "changed",
        title: m.access_refuse_changed(),
        hint: m.access_refuse_reloaded_hint(),
        reload: true,
      };
  }
  return { kind: "other", title: errorMessage(error), hint: null, reload: false };
}
