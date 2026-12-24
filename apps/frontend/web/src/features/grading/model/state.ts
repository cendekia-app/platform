import type { ClassReportLine, Gradebook, GradebookLine } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

type State = { label: string; tone: BadgeTone };

/** Where a subject stands, in the order its teacher works. */
export function bookState(
  book: Pick<
    GradebookLine | Gradebook,
    "status" | "returnReason" | "complete" | "pupils" | "assessments" | "reporting"
  >,
): State {
  if (book.status === "submitted") return { label: m.grd_state_submitted(), tone: "success" };
  if (book.returnReason) return { label: m.grd_state_returned(), tone: "warning" };
  if (book.pupils > 0 && book.complete === book.pupils)
    return { label: m.grd_state_ready(), tone: "info" };
  const begun = book.complete > 0 || (book.reporting === "score" && book.assessments > 0);
  return begun
    ? { label: m.grd_state_filling(), tone: "neutral" }
    : { label: m.grd_state_new(), tone: "neutral" };
}

/** Whose turn a class is. */
export function reportState(report: Pick<ClassReportLine, "status" | "returnReason">): State {
  if (report.status === "published") return { label: m.rep_state_published(), tone: "success" };
  if (report.status === "submitted") return { label: m.rep_state_submitted(), tone: "warning" };
  if (report.returnReason) return { label: m.rep_state_returned(), tone: "warning" };
  return { label: m.rep_state_draft(), tone: "neutral" };
}
