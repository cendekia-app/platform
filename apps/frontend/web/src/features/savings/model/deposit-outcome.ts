import { ApiError } from "@cendekia/api-client";

/** Refusals the server gives only after it read the request body: malformed input and domain validation. */
const refusedAfterReading = new Set([400, 422]);

/**
 * Refusals the server gives before it reads the key: no session, no permission, or a module or unit that is not
 * there. They prove nothing about an earlier attempt under the same key, which the server may have recorded.
 */
const refusedBeforeReading = new Set([401, 403, 404]);

/**
 * Whether a failed deposit was refused for certain, so the server holds nothing under its key and the key can go.
 * A 400 or 422 is, unless its problem type names the idempotency key (a key mismatch). A 401, 403 or 404 is only on
 * the first attempt, when nothing was sent under the key before. Anything else (a lost answer, a timeout, a key
 * conflict, a 5xx) leaves the outcome unknown, and the deposit stays tied to its key.
 */
export function isKnownRefusal(
  error: unknown,
  { firstAttempt }: { firstAttempt: boolean },
): boolean {
  if (!(error instanceof ApiError)) return false;
  if (refusedBeforeReading.has(error.status)) return firstAttempt;
  return refusedAfterReading.has(error.status) && !/idempotency/i.test(error.type ?? "");
}
