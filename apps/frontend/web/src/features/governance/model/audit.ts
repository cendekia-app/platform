import type { AuditFinding, FoundationAudit } from "@cendekia/api-client/consolidation";
import { formatShortDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import type { Viewer } from "./reader";

type Mark = { text: string; tone: BadgeTone };

const settled = ({ state }: Pick<AuditFinding, "state">) =>
  state === "accepted" || state === "withdrawn";

export const openFindings = ({ findings }: Pick<FoundationAudit, "findings">) =>
  findings.filter((finding) => !settled(finding));

/** How far an audit is on a day. */
export function auditMark(
  audit: Pick<FoundationAudit, "closedOn" | "startsOn" | "endsOn" | "findings">,
  today: string,
): Mark {
  if (audit.closedOn) return { text: m.gov_audit_closed(), tone: "success" };
  if (audit.startsOn > today) return { text: m.gov_audit_planned(), tone: "neutral" };
  if (audit.endsOn >= today) return { text: m.gov_audit_running(), tone: "info" };
  return openFindings(audit).length
    ? { text: m.gov_audit_follow(), tone: "warning" }
    : { text: m.gov_audit_ready(), tone: "info" };
}

/** Whose turn it is. Red is kept for a day that has passed. */
export function findingMark(
  { state, late, dueOn }: Pick<AuditFinding, "state" | "late" | "dueOn">,
  viewer: Viewer,
): Mark {
  switch (state) {
    case "draft":
      return { text: m.gov_draft(), tone: "neutral" };
    case "accepted":
      return { text: m.gov_finding_done(), tone: "success" };
    case "withdrawn":
      return { text: m.gov_withdrawn(), tone: "neutral" };
    case "answered":
      return viewer === "office"
        ? { text: m.gov_finding_check(), tone: "warning" }
        : { text: m.gov_finding_with_office(), tone: "info" };
    case "sent":
    default:
      if (late)
        return { text: m.gov_finding_late({ day: formatShortDate(dueOn) }), tone: "danger" };
      return viewer === "school"
        ? { text: m.gov_finding_answer(), tone: "warning" }
        : { text: m.gov_finding_with_school(), tone: "info" };
  }
}

export type Waiting = { audit: FoundationAudit; finding: AuditFinding };

/** What the reader has to look at: their own turn first, then what is late, the oldest day first (UX-001). */
export function waitingFindings(audits: readonly FoundationAudit[], viewer: Viewer): Waiting[] {
  const mine = viewer === "office" ? "answered" : viewer === "school" ? "sent" : undefined;
  const rank = ({ finding }: Waiting) => (finding.state === mine ? 0 : 1);
  return audits
    .flatMap((audit) => audit.findings.map((finding) => ({ audit, finding })))
    .filter(({ finding }) => finding.state === mine || finding.late)
    .toSorted((a, b) => rank(a) - rank(b) || a.finding.dueOn.localeCompare(b.finding.dueOn));
}

export const weights: Record<AuditFinding["weight"], () => string> = {
  high: m.gov_weight_high,
  medium: m.gov_weight_medium,
  low: m.gov_weight_low,
};
