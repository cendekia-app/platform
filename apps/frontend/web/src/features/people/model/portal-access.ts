import type { GuardianAccess, StudentAccess } from "@cendekia/api-client/auth";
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

/** The sign-in and the latest invitation of a guardian or a student. */
export type Access = Pick<GuardianAccess | StudentAccess, "link" | "invitation">;

/** What is already under way. An invitation that ended counts as none. */
export function openStep({ link, invitation }: Access) {
  if (link) return "linked";
  return invitation?.status === "pending" ? "invited" : undefined;
}

/** The step the office is at with this guardian. */
export const accessStep = (access: GuardianAccess) =>
  openStep(access) ?? (access.pinSet && access.children.length > 0 ? "ready" : "blocked");

/** The step the office is at with this student. An open invitation is no use while something is missing. */
export const studentStep = (access: StudentAccess) =>
  openStep(access) ?? (access.standing === "ready" ? "ready" : "blocked");

/** What keeps a student from signing in, in words; undefined when nothing does. */
export const studentObstacle: Record<StudentAccess["standing"], (() => string) | undefined> = {
  ready: undefined,
  off: m.student_account_off,
  left: m.student_account_left,
  consent_missing: m.student_account_consent,
};
