import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

import { errorMessage } from "~/api/errors";

/** Why a support grant change was refused, in words for the person. `reload` means the page showed stale data. */
export type SupportRefusal = { title: string; hint: string | null; reload: boolean };

/** Reads a failed grant or revoke (spec 0005 `support-grant-active`, `support-grant-ended`). */
export function supportRefusal(error: unknown): SupportRefusal {
  const problem = error instanceof ApiError ? error.type?.split("/problems/")[1] : undefined;
  if (problem === "support-grant-active")
    return {
      title: m.access_support_refuse_active(),
      hint: m.access_support_refuse_active_hint(),
      reload: true,
    };
  if (problem === "support-grant-ended")
    return {
      title: m.access_support_refuse_ended(),
      hint: m.access_support_refuse_ended_hint(),
      reload: true,
    };
  return { title: errorMessage(error), hint: null, reload: false };
}
