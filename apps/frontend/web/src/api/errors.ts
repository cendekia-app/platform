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
