import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

export function problem(error: unknown) {
  if (error instanceof ApiError) {
    switch (error.type?.split("/").pop()) {
      case "student-already-enrolled":
        return m.enrol_duplicate();
      case "student-not-active":
        return m.enrol_inactive();
      case "class-group-archived":
        return m.enrol_archived();
      case "class-group-wrong-year":
        return m.enrol_year();
      case "effective-date-outside-semester":
        return m.enrol_outside();
      case "placement-date-invalid":
        return m.enrol_move_date();
      case "enrolment-ended":
        return m.enrol_move_ended();
    }
    if (error.status === 403) return m.period_denied();
    if (error.status === 412 || error.status === 409) return m.enrol_conflict();
  }
  return m.period_error();
}
