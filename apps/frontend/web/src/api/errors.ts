import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

/** A request the server refused for a reason the person can fix (validation, permission, conflict). */
export function isClientError(error: unknown): error is ApiError {
  return error instanceof ApiError && error.status < 500;
}

/** Whether the request never reached the server: fetch rejects with a TypeError when offline. */
export function isNetworkError(error: unknown): boolean {
  return error instanceof TypeError;
}

/**
 * What to tell the person about a failed request, in plain Indonesian. The backend writes a refusal's title for
 * people (RFC 9457), so it is shown as is; anything else gets a generic message, never a stack or status code.
 */
export function errorMessage(error: unknown): string {
  if (isClientError(error)) return error.title;
  if (isNetworkError(error)) return m.error_offline();
  return m.error_unexpected();
}

/** The code of a refusal, the last part of its `type` (`https://cendekia.app/problems/<code>`). */
export const problemCode = (error: unknown) =>
  error instanceof ApiError ? error.type?.split("/").pop() : undefined;

/**
 * Which status screen a failed route shows (spec 0031 FR-006): a module that is off or a missing permission is 403,
 * another unit's record or an unknown one is 404, and anything else is a crash (500). The code comes from the
 * problem's `type` (`https://cendekia.app/problems/<code>`); a 403 without a known code counts as `forbidden`.
 */
export type Refusal = "module-not-active" | "forbidden" | "not-found" | "crash";

export function refusalOf(error: unknown): Refusal {
  if (!(error instanceof ApiError)) return "crash";
  if (error.status === 404) return "not-found";
  if (error.status !== 403) return "crash";
  return error.type?.endsWith("/problems/module-not-active") ? "module-not-active" : "forbidden";
}

/** A mistake found before anything is sent. Its message is shown beside the field, so no toast repeats it. */
export class FormError extends Error {}
