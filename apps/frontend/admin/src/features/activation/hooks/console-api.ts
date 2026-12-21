import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

export const readOptions = { cache: "no-store", redirect: "error" } as const;
export function writeOptions(key: string) {
  return { ...readOptions, headers: { "Idempotency-Key": key } };
}
export function forbidden(error: unknown) {
  return error instanceof ApiError && (error.status === 401 || error.status === 403);
}
export function consoleError(error: unknown) {
  if (forbidden(error)) return m.console_denied();
  if (error instanceof ApiError && error.status === 501) return m.console_unavailable();
  return m.activation_failed();
}
