/** A submission's identity: what it sends, tied to the Idempotency-Key it goes under. */
export type HeldKey = { key: string; body: string };

/**
 * The key to send for a submission. A retry of the same submission (same body) reuses the key it first went under,
 * so the server never records it twice; a changed body is a different submission and gets a new key.
 */
export function keyFor(held: HeldKey | undefined, body: string, make: () => string): HeldKey {
  return held && held.body === body ? held : { key: make(), body };
}
