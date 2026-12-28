import type { GuardianLink } from "@cendekia/api-client/people";
import type { ConsentDecision, ConsentPurpose } from "@cendekia/api-client/privacy";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export type Guardian = Pick<GuardianLink, "guardianId" | "authorityId" | "authorityStatus"> & {
  name: string;
};
/** One guardian's answer to one purpose; no decision yet when they were never asked. */
export type Answer = { purpose: ConsentPurpose; decision?: ConsentDecision };

export const decisions: Record<
  ConsentDecision["decision"],
  { label: () => string; tone: BadgeTone }
> = {
  given: { label: m.privacy_consent_given, tone: "success" },
  refused: { label: m.privacy_consent_refused, tone: "neutral" },
  withdrawn: { label: m.privacy_consent_withdrawn, tone: "neutral" },
};
export const evidences: Record<ConsentDecision["evidence"], () => string> = {
  signed_form: m.privacy_evidence_form,
  witnessed_in_person: m.privacy_evidence_witnessed,
};

/** The child's guardians by name. One whose link ended stays while an answer of theirs can still be withdrawn. */
export function guardiansOf(
  links: readonly GuardianLink[],
  latest: readonly ConsentDecision[],
): Guardian[] {
  const kept = links.filter(
    (link) =>
      !link.endedAt ||
      latest.some((row) => row.guardianId === link.guardianId && row.decision === "given"),
  );
  const current = kept.toSorted((a, b) => Number(Boolean(a.endedAt)) - Number(Boolean(b.endedAt)));
  return current
    .filter(
      (link, index) => current.findIndex((row) => row.guardianId === link.guardianId) === index,
    )
    .map(({ guardianId, guardianName, authorityId, authorityStatus, endedAt }) => ({
      guardianId,
      name: guardianName ?? m.privacy_guardian_unknown(),
      // A guardian who no longer cares for the child can take an answer back, never give a new one.
      authorityId: endedAt ? undefined : authorityId,
      authorityStatus: endedAt ? undefined : authorityStatus,
    }));
}

/** Each purpose in use with the guardian's latest answer; a closed purpose stays only where it was answered. */
export function answersOf(
  guardianId: string,
  purposes: readonly ConsentPurpose[],
  latest: readonly ConsentDecision[],
): Answer[] {
  return purposes
    .map((purpose) => ({
      purpose,
      decision: latest.find((row) => row.guardianId === guardianId && row.purposeId === purpose.id),
    }))
    .filter(({ purpose, decision }) => purpose.active || decision);
}

/** What the office can record next: a withdrawal of a standing yes, or a new answer from a verified guardian. */
export function nextStep(guardian: Guardian, { purpose, decision }: Answer) {
  if (decision?.decision === "given") return "withdraw";
  if (!purpose.active) return "closed";
  return guardian.authorityId && guardian.authorityStatus === "verified" ? "ask" : "unverified";
}
