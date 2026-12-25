import type { Import, ImportStatus } from "@cendekia/api-client/importer";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export const sheetText = {
  students: m.imp_students,
  guardians: m.imp_guardians,
  staff: m.imp_staff,
  class_groups: m.imp_class_groups,
};
export const kindText = { workbook: m.imp_workbook, ...sheetText };

export const importMark: Record<ImportStatus, { tone: BadgeTone; text: () => string }> = {
  validating: { tone: "info", text: m.imp_state_checking },
  ready: { tone: "warning", text: m.imp_state_ready },
  has_errors: { tone: "warning", text: m.imp_state_errors },
  committing: { tone: "info", text: m.imp_state_saving },
  committed: { tone: "success", text: m.imp_state_saved },
  cancelled: { tone: "neutral", text: m.imp_state_cancelled },
  expired: { tone: "neutral", text: m.imp_expired },
  failed: { tone: "danger", text: m.imp_state_failed },
};

export const isRunning = (record?: Import) =>
  record?.status === "validating" || record?.status === "committing";
export const isOpen = (record: Import) =>
  record.status === "ready" || record.status === "has_errors";

/** What saving the file changes, over all its sheets. */
export function importTotals({ counts }: Pick<Import, "counts">) {
  const sum = (of: (sheet: Import["counts"][number]) => number) =>
    counts.reduce((total, sheet) => total + of(sheet), 0);
  return {
    created: sum((s) => s.create),
    updated: sum((s) => s.update),
    same: sum((s) => s.unchanged),
    errors: sum((s) => s.error),
    skipped: sum((s) => s.excluded),
  };
}
