import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

/** Says in plain words why the API refused a class group request. */
export function groupProblem(error: unknown) {
  if (error instanceof ApiError) {
    if (error.status === 403) return m.period_denied();
    switch (error.type?.split("/").pop()) {
      case "class-group-name-taken":
        return m.group_duplicate();
      case "staff-not-assignable":
        return m.group_unavailable();
      case "homeroom-date-invalid":
        return m.group_date();
      case "school-year-closed":
      case "grade-level-archived":
        return m.group_invalid();
    }
    if (error.status === 422) return m.period_invalid();
  }
  return m.period_error();
}
