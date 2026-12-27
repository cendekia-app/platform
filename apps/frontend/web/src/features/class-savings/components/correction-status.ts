import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { CorrectionStatus, LineStatus } from "../model/deposit-history";

type Meta = { label: () => string; tone: BadgeTone };

export const correctionMeta: Record<CorrectionStatus, Meta> = {
  pending: { label: m.correction_status_pending, tone: "warning" },
  approved: { label: m.correction_status_approved, tone: "success" },
  rejected: { label: m.correction_status_rejected, tone: "danger" },
  cancelled: { label: m.correction_status_cancelled, tone: "neutral" },
};

export const lineMeta: Record<LineStatus, Meta> = {
  pending: { label: m.correction_line_pending, tone: "warning" },
  credited: { label: m.correction_line_credited, tone: "success" },
  voided: { label: m.correction_line_voided, tone: "neutral" },
  corrected: { label: m.correction_line_corrected, tone: "info" },
};

export const channelText = (channel: "collective" | "teller") =>
  channel === "collective" ? m.correction_channel_class() : m.correction_channel_teller();

/** Midday in Indonesia, so the date never slips a day in any of its zones. */
export const dayText = (day: string) => formatDate(new Date(`${day}T05:00:00Z`));
