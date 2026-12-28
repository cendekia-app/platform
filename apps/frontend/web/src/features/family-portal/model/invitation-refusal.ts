import { ApiError } from "@cendekia/api-client";

const over = new Set([
  "invitation-expired",
  "invitation-revoked",
  "invitation-used",
  "invitation-not-found",
  "invitation-no-longer-valid",
]);

/**
 * What a refused invitation asks of the invited person: a new invitation, the invited address, or, with the server's own
 * sentence, another try. Undefined when nobody refused it and the same try may work later.
 */
export function invitationRefusal(error: unknown) {
  if (!(error instanceof ApiError) || error.status >= 500) return undefined;
  const code = error.type?.split("/problems/")[1] ?? "";
  if (over.has(code)) return { kind: "over" as const };
  if (code === "invitation-email-mismatch") return { kind: "other-email" as const };
  return { kind: "told" as const, text: error.title };
}
