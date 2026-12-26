import type { GuardianAccess } from "@cendekia/api-client/auth";
import type { GuardianLink } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

/** What still keeps a guardian from seeing one child, or `visible`. */
export type Sight = "visible" | "unverified" | "unasked";

export const sightLabel: Record<Sight, () => string> = {
  visible: m.portal_access_visible,
  unverified: m.portal_access_unverified,
  unasked: m.portal_access_unasked,
};

/**
 * One row per child linked now. The server decides who is visible; for the others the link says whether the office
 * still has to check the guardian's authority, and otherwise the consent is what is missing.
 */
export function childSights(links: readonly GuardianLink[], access: GuardianAccess) {
  const visible = new Set(access.children.map((child) => child.id));
  return links
    .filter((link) => !link.endedAt)
    .map((link) => ({
      id: link.studentId,
      name: link.studentName ?? "-",
      sight: visible.has(link.studentId)
        ? ("visible" as const)
        : link.authorityStatus === "verified"
          ? ("unasked" as const)
          : ("unverified" as const),
    }));
}

/** The step the office is at with this guardian. An invitation that ended counts as none. */
export function accessStep(access: GuardianAccess) {
  if (access.link) return "linked";
  if (access.invitation?.status === "pending") return "invited";
  return access.pinSet && access.children.length > 0 ? "ready" : "blocked";
}
