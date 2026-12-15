import { ApiError } from "@cendekia/api-client";

/** Refusals that, on a first attempt, prove nothing was recorded: no deposit was ever sent under the key before. */
const refusals = new Set([400, 401, 403, 404, 422]);

/**
 * Whether a failed deposit was refused for certain, so the server holds nothing under its key and the key can go.
 * Only a first attempt can prove that: a 400, 401, 403, 404 or 422, unless its problem type names the idempotency
 * key (a key mismatch). On a resend nothing does, because the server checks the unit, the session and the body before
 * it reads the key, so a refusal says nothing about an earlier attempt it may have recorded. Anything else (a lost
 * answer, a timeout, a key conflict, a 5xx) leaves the outcome unknown, and the deposit stays tied to its key.
 */
export function isKnownRefusal(
  error: unknown,
  { firstAttempt }: { firstAttempt: boolean },
): boolean {
  if (!firstAttempt || !(error instanceof ApiError)) return false;
  return refusals.has(error.status) && !/idempotency/i.test(error.type ?? "");
}
