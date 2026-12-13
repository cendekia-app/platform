import { ApiError } from "@cendekia/api-client";

/** Statuses that say nothing about whether the server recorded the deposit: a timeout, a conflict, too early or busy. */
const undecided = new Set([408, 409, 425, 429]);

/**
 * Whether a failed deposit was refused for certain, so the server recorded nothing under its key: a 4xx answer such as
 * a validation or domain error. A lost answer, a timeout, a 5xx, a key conflict (409) or a key mismatch (a problem
 * type naming the idempotency key) leaves the outcome unknown, and the deposit stays tied to its key.
 */
export function isKnownRefusal(error: unknown): boolean {
  if (!(error instanceof ApiError)) return false;
  if (error.status < 400 || error.status >= 500 || undecided.has(error.status)) return false;
  return !/idempotency/i.test(error.type ?? "");
}
