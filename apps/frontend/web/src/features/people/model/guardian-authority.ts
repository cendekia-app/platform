import type { GuardianLink, UpdateGuardianLinkRequest } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

export type AuthorityDocument = NonNullable<GuardianLink["authorityDocument"]>;
type Status = NonNullable<GuardianLink["authorityStatus"]>;

export const authorityLabel: Record<Status, () => string> = {
  unverified: m.authority_unverified,
  verified: m.authority_verified,
  expired: m.authority_expired,
  revoked: m.authority_revoked,
};
export const authorityTone = {
  unverified: "warning",
  verified: "success",
  expired: "warning",
  revoked: "neutral",
} as const;
export const documentLabel: Record<AuthorityDocument, () => string> = {
  birth_certificate: m.authority_birth_certificate,
  family_card: m.authority_family_card,
  court_order: m.authority_court_order,
};

const parent = (relationship: GuardianLink["relationship"]) =>
  relationship === "father" || relationship === "mother";

/** A father or mother shows a civil record or the court's custody order; anyone else needs the court's guardianship. */
export const authorityDocuments = (
  relationship: GuardianLink["relationship"],
): readonly AuthorityDocument[] =>
  parent(relationship) ? ["birth_certificate", "family_card", "court_order"] : ["court_order"];

export const authorityChange = (
  relationship: GuardianLink["relationship"],
  seen: { document: AuthorityDocument; seenOn: string; until?: string },
): UpdateGuardianLinkRequest => ({
  authority: {
    basis: parent(relationship) ? "parental_authority" : "legal_guardianship",
    document: seen.document,
    seenOn: seen.seenOn,
    validFrom: seen.seenOn,
    validUntil: seen.until,
  },
});
