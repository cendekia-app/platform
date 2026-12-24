import type { LeavePlan, LeaveRecord } from "@cendekia/api-client/boarding";
import { formatDateTime, formatIsoDate, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { collectorRelations, relationName } from "./collector";
import { shortPlainDay } from "./day-text";
import { formText } from "./form-text";

type Words<T extends string> = Record<T, () => string>;

export const leaveKinds: Words<LeavePlan["kind"]> = {
  home: m.brd_home,
  family: m.brd_family,
  errand: m.brd_errand,
  medical: m.brd_medical,
};

/** Who may take a pupil out on the word of a guardian. Staff do so only for a health facility. */
export const companies: Words<Exclude<LeavePlan["company"], "staff">> = {
  guardian: m.brd_guardian,
  named: m.brd_named,
  alone: m.brd_alone,
};

const states: Record<LeaveRecord["state"], { name: () => string; tone: BadgeTone }> = {
  asked: { name: m.brd_state_asked, tone: "warning" },
  approved: { name: m.brd_state_approved, tone: "info" },
  refused: { name: m.brd_state_refused, tone: "neutral" },
  cancelled: { name: m.brd_state_cancelled, tone: "neutral" },
  outside: { name: m.brd_state_outside, tone: "info" },
  returned: { name: m.brd_state_returned, tone: "success" },
  expired: { name: m.brd_state_expired, tone: "neutral" },
};

/** Where a leave stands, in a word. A pupil who is still outside after the moment agreed stands out. */
export const standingOf = ({ state, late }: LeaveRecord) =>
  state === "outside" && late
    ? { name: m.brd_late(), tone: "danger" as const }
    : { name: states[state].name(), tone: states[state].tone };

/** Who goes along, in one line. */
export function companyLine(leave: LeavePlan): string {
  if (leave.company === "named")
    return m.brd_with_named({
      name: leave.companionName,
      relation: relationName(leave.companionRelationship),
    });
  return {
    guardian: m.brd_with_guardian,
    staff: m.brd_with_staff,
    alone: m.brd_with_nobody,
  }[leave.company]();
}

export const momentText = (iso: string) => formatDateTime(new Date(iso));

/** "12 Feb 2027 – 13 Feb 2027, 12.00", or "12 Feb 2027 – 12.00" for a pupil who is due back the same day. */
export function leaveSpan({ begins, dueAt }: Pick<LeavePlan, "begins" | "dueAt">): string {
  const due = new Date(dueAt);
  const end = formatIsoDate(due) === begins ? formatTime(due).slice(0, 5) : formatDateTime(due);
  return `${shortPlainDay(begins)} – ${end}`;
}

const keyOf = <T extends string>(words: Words<T>, asked: string, otherwise: T): T =>
  (Object.keys(words) as T[]).find((key) => key === asked) ?? otherwise;

/** The leave a form describes; the time of day is the school's. */
export function planOf(form: FormData, company: LeavePlan["company"], today: string): LeavePlan {
  const named = company === "named";
  return {
    kind: keyOf(leaveKinds, formText(form, "kind"), "errand"),
    reason: formText(form, "reason"),
    begins: formText(form, "begins") || today,
    dueAt: `${formText(form, "dueDay")}T${formText(form, "dueTime")}:00+07:00`,
    company,
    companionName: named ? formText(form, "companionName") : "",
    companionRelationship: named
      ? keyOf(collectorRelations, formText(form, "companionRelationship"), "other")
      : "",
  };
}
