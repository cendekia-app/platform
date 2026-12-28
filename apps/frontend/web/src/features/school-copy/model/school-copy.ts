import type { Export } from "@cendekia/api-client/importer";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

/** The export queue also makes lists; this page shows only the school's own copies. */
export const SCHOOL_COPY = "importer.school_copy";

export const isMaking = (copy: Pick<Export, "status">) =>
  copy.status === "queued" || copy.status === "running";

type State = { tone: "info" | "success" | "danger" | "neutral"; label: string; detail?: string };

export function copyState(copy: Pick<Export, "status" | "errorCode" | "expiresAt">): State {
  if (isMaking(copy)) return { tone: "info", label: m.copy_making(), detail: m.copy_making_hint() };
  if (copy.status === "succeeded")
    return {
      tone: "success",
      label: m.copy_ready(),
      detail: copy.expiresAt
        ? m.copy_until({ time: formatDateTime(new Date(copy.expiresAt)) })
        : undefined,
    };
  if (copy.status === "expired")
    return { tone: "neutral", label: m.copy_expired(), detail: m.copy_expired_hint() };
  return {
    tone: "danger",
    label: m.copy_failed(),
    detail: copy.errorCode === "books-mismatch" ? m.copy_mismatch() : m.copy_failed_hint(),
  };
}
