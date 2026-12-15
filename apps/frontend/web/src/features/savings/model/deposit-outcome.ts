import { isClientError } from "~/api/errors";

/**
 * Whether a failed deposit was refused, so nothing was recorded and its lines may be corrected under a new key. A
 * network error or a 5xx gives no answer, and a 409 means an attempt with the same key may still be committing, so
 * both leave the deposit unconfirmed.
 */
export function wasRefused(error: unknown): boolean {
  return isClientError(error) && error.status !== 409;
}
