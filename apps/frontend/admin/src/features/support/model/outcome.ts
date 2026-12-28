import { ApiError } from "@cendekia/api-client";

/** Refusals given before the server looks for an earlier request with the same key, so they say nothing about it. */
const beforeLookup = new Set([401, 403, 429]);

/** True while nobody knows whether a message was saved: the answer was lost, now or at an earlier try. */
export function isUnsure(error: unknown, before: boolean) {
  if (!(error instanceof ApiError) || error.status >= 500) return true;
  return before && beforeLookup.has(error.status);
}
