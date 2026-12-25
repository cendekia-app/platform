import type {
  HolidayForm,
  LeaveCompanyForm,
  LeavePlan,
  LeaveRecord,
} from "@cendekia/api-client/boarding";
import { formatDateTime, formatIsoDate, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { collectorRelations, relationName } from "./collector";
import { shortPlainDay } from "./day-text";
import { formText } from "./form-text";

type Words<T extends string> = Record<T, () => string>;

/** What somebody may ask a leave for. */
export const askedKinds: Words<LeavePlan["kind"]> = {
  home: m.brd_home,
  family: m.brd_family,
  errand: m.brd_errand,
  medical: m.brd_medical,
};
export const leaveKinds: Words<LeaveRecord["kind"]> = { ...askedKinds, holiday: m.brd_holiday };

/** Who may take a pupil out on the word of a guardian. Staff do so only for a health facility. */
export const companies: Words<Exclude<LeavePlan["company"], "staff">> = {
  guardian: m.brd_guardian,
  named: m.brd_named,
  alone: m.brd_alone,
};

/** Who takes a pupil home when the whole dormitory goes. */
export const holidayCompanies: Words<LeaveCompanyForm["company"]> = {
  guardian: m.hol_by_guardian,
  named: m.hol_by_other,
  alone: m.hol_by_alone,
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

type Company = Pick<LeaveRecord, "company" | "companionName" | "companionRelationship">;

/** Who goes along, in one line. */
export function companyLine(leave: Company): string {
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

/** Who takes a pupil home on a holiday, in one line. */
export const pickupLine = (leave: Company): string =>
  leave.company === "named"
    ? m.hol_by_named({
        name: leave.companionName,
        relation: relationName(leave.companionRelationship),
      })
    : leave.company === "guardian"
      ? m.hol_by_guardian()
      : m.hol_by_alone();

/** "13 Feb 2027, 08.00 – 28 Feb 2027, 17.00". */
export const holidaySpan = ({ from, dueAt }: Pick<HolidayForm, "from" | "dueAt">): string =>
  `${formatDateTime(new Date(from))} – ${formatDateTime(new Date(dueAt))}`;

/** "12 Feb 2027 – 13 Feb 2027, 12.00", or "12 Feb 2027 – 12.00" for a pupil who is due back the same day. */
export function leaveSpan({ begins, dueAt }: Pick<LeavePlan, "begins" | "dueAt">): string {
  const due = new Date(dueAt);
  const end = formatIsoDate(due) === begins ? formatTime(due).slice(0, 5) : formatDateTime(due);
  return `${shortPlainDay(begins)} – ${end}`;
}

const keyOf = <T extends string>(words: Words<T>, asked: string, otherwise: T): T =>
  (Object.keys(words) as T[]).find((key) => key === asked) ?? otherwise;

/** The moment a form describes with a day and a time; the time is the school's. */
export const momentOf = (form: FormData, day: string, time: string) =>
  `${formText(form, day)}T${formText(form, time)}:00+07:00`;

/** Who goes along, as a form describes it. */
export function companyOf<T extends LeavePlan["company"]>(form: FormData, company: T) {
  const named = company === "named";
  return {
    company,
    companionName: named ? formText(form, "companionName") : "",
    companionRelationship: named
      ? keyOf(collectorRelations, formText(form, "companionRelationship"), "other")
      : ("" as const),
  };
}

/** The leave a form describes. */
export const planOf = (
  form: FormData,
  company: LeavePlan["company"],
  today: string,
): LeavePlan => ({
  kind: keyOf(askedKinds, formText(form, "kind"), "errand"),
  reason: formText(form, "reason"),
  begins: formText(form, "begins") || today,
  dueAt: momentOf(form, "dueDay", "dueTime"),
  ...companyOf(form, company),
});
