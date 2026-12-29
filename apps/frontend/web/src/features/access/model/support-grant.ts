import { m } from "@cendekia/i18n/messages";

/** What console staff may do in the unit: look, or also change (never finance writes or approvals, spec 0005 BR-007). */
export type SupportLevel = "read" | "write";

/** A support grant as the page shows it (spec 0005 FR-021). */
export type SupportGrant = {
  id: string;
  level: SupportLevel;
  reason: string;
  startsAt: Date;
  expiresAt: Date;
  active: boolean;
};

/** What the principal fills in to grant access. */
export type SupportGrantForm = { level: SupportLevel; hours: number; reason: string };

/** Spec 0005 NFR-004: a support grant lasts 1 to 72 hours; the reason is 5 to 500 characters. */
export const minHours = 1;
export const maxHours = 72;
const minReason = 5;
export const maxReason = 500;

/** Keeps a typed duration to whole hours within the limits; anything that is not a number becomes the minimum. */
export function clampHours(hours: number): number {
  if (!Number.isFinite(hours)) return minHours;
  return Math.min(maxHours, Math.max(minHours, Math.round(hours)));
}

/** Why the reason cannot be sent yet, or null when it can. */
export function reasonError(reason: string): string | null {
  const length = reason.trim().length;
  if (length < minReason) return m.access_support_reason_short({ min: minReason });
  if (length > maxReason) return m.access_support_reason_long({ max: maxReason });
  return null;
}

/** The grant in force now: active, not yet past its end. The API lists newest first, so the first match is it. */
export function activeGrant(grants: readonly SupportGrant[], now: Date): SupportGrant | null {
  return grants.find((grant) => grant.active && grant.expiresAt.getTime() > now.getTime()) ?? null;
}

/** "Sisa 2 jam 5 menit", rounded up to the minute so a grant never reads as ended while it still holds. */
export function remainingText(expiresAt: Date, now: Date): string {
  const left = expiresAt.getTime() - now.getTime();
  if (left <= 0) return m.access_support_ended();
  // Whole minutes still left: the page's clock lags, so rounding up would show more than was given.
  const minutes = Math.max(1, Math.floor(left / 60_000));
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  if (hours === 0) return m.access_support_left_minutes({ minutes: rest });
  if (rest === 0) return m.access_support_left_hours({ hours });
  return m.access_support_left_both({ hours, minutes: rest });
}
