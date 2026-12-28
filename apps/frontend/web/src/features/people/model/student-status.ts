import { ApiError } from "@cendekia/api-client";
import type {
  GraduateRequest,
  IncomingTransferSummaryStatus,
  ReinstateRequest,
  StatusEntry,
  Student,
  StudentStatus,
  TransferOutRequest,
  WithdrawRequest,
} from "@cendekia/api-client/people";
import type { ClassPlacementEndReason } from "@cendekia/api-client/roster";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

export type ChangeKind = "transfer" | "graduate" | "withdraw" | "reinstate";
export type StatusChange =
  | { kind: "transfer"; body: TransferOutRequest }
  | { kind: "graduate"; body: GraduateRequest }
  | { kind: "withdraw"; body: WithdrawRequest }
  | { kind: "reinstate"; body: ReinstateRequest };

/** The destination option for a school that is not one of the foundation's units. */
export const otherSchool = "other";

export const day = (iso: string) => formatDate(new Date(iso));

export const statusLabel: Record<StudentStatus, () => string> = {
  active: m.enrol_active,
  transferred_out: m.student_moved,
  graduated: m.student_graduated,
  withdrawn: m.student_withdrawn,
};
export const eventLabel: Record<StatusEntry["event"], () => string> = {
  registered: m.student_registered,
  transferred_in: m.student_arrived,
  transferred_out: m.student_moved,
  graduated: m.student_graduated,
  withdrawn: m.student_withdrawn,
  reinstated: m.student_reinstated,
};
export const reasonLabel: Record<WithdrawRequest["reason"], () => string> = {
  moved_away: m.student_moved_away,
  dropped_out: m.student_dropped_out,
  deceased: m.student_deceased,
  other: m.student_other_reason,
};
export const placementEnd: Record<ClassPlacementEndReason, () => string> = {
  transferred_out: m.student_moved,
  graduated: m.student_graduated,
  withdrawn: m.student_withdrawn,
  entered_in_error: m.student_entered_in_error,
};
export const offerLabel: Record<IncomingTransferSummaryStatus, () => string> = {
  pending: m.transfer_pending,
  accepted: m.transfer_accepted,
  declined: m.transfer_declined,
  expired: m.transfer_expired,
  cancelled: m.transfer_cancelled,
};

/** Says why and since when a student who left is read-only, for example "Pindah ke MTs Contoh pada 12 Januari 2027". */
export function departure(student: Student, history: readonly StatusEntry[] = []): string {
  const date = day(student.statusSince);
  if (student.status === "graduated") return m.student_since_graduated({ date });
  if (student.status === "withdrawn") return m.student_since_withdrawn({ date });
  const school = history.find((e) => e.event === "transferred_out")?.destinationSchoolName;
  return school ? m.student_since_moved_to({ school, date }) : m.student_since_moved({ date });
}

/** Reads the change form. Empty optional fields stay out of the request. */
export function statusChange(kind: ChangeKind, form: FormData): StatusChange {
  const field = (name: string) => {
    const value = form.get(name);
    return typeof value === "string" ? value.trim() : "";
  };
  const effectiveOn = field("date");
  const note = field("note") || undefined;
  switch (kind) {
    case "graduate":
      return { kind, body: { effectiveOn } };
    case "reinstate":
      return { kind, body: { reason: field("reason") } };
    case "withdraw":
      return {
        kind,
        body: { effectiveOn, note, reason: field("reason") as WithdrawRequest["reason"] },
      };
    case "transfer":
      break;
  }
  const unitId = field("destination");
  return {
    kind,
    body: {
      effectiveOn,
      note,
      destination:
        unitId === otherSchool
          ? {
              kind: "other_school",
              schoolName: field("school"),
              npsn: field("npsn") || undefined,
            }
          : { kind: "within_foundation", unitId },
    },
  };
}

const refusals: Record<string, () => string> = {
  "duplicate-nis": m.pupil_dup_nis,
  "duplicate-nisn": m.pupil_dup_nisn,
  "student-read-only": m.pupil_readonly,
  "version-conflict": m.pupil_conflict,
  "destination-unit-invalid": m.student_bad_destination,
  "student-not-reinstatable": m.student_already_active,
  "transfer-already-accepted": m.student_already_accepted,
  "transfer-not-pending": m.transfer_decided,
  "audit-unavailable": m.student_audit_down,
  forbidden: m.pupil_denied,
};

/** Explains a refusal in the app's own words; the server's text is never repeated. */
export function studentProblem(error: unknown): string {
  if (!(error instanceof ApiError)) return m.pupil_error();
  const code = error.type?.split("/").pop() ?? "";
  if (code === "validation-failed")
    return error.errors.some((e) => e.location === "body.effectiveOn")
      ? m.student_bad_date()
      : m.pupil_check();
  if (error.status === 403) return m.pupil_denied();
  const limit = error.errors.find((e) => e.location === "quota.limit")?.message;
  if (limit) return m.pupil_limit({ limit: formatNumber(Number(limit)) });
  return (refusals[code] ?? m.pupil_error)();
}
