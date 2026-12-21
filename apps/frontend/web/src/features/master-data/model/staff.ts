import { ApiError } from "@cendekia/api-client";
import { FirstAssignmentPosition, type CreateStaffRequest } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

export type StaffPermissions = Record<
  "create" | "match" | "list" | "read" | "assign" | "change" | "end",
  boolean
>;
export const positions = {
  principal: m.staff_principal,
  vice_principal: m.staff_vice_principal,
  teacher: m.staff_teacher,
  treasurer: m.staff_treasurer,
  administration: m.staff_administration,
  operator: m.staff_operator,
  counselor: m.staff_counselor,
  librarian: m.staff_librarian,
  support: m.staff_support,
  other: m.staff_other,
} satisfies Record<FirstAssignmentPosition, () => string>;
export const identifiers = ["nik", "nip", "nuptk", "email"] as const;
export function field(data: FormData, name: string) {
  const value = data.get(name);
  return typeof value === "string" ? value.trim() : "";
}
export function position(data: FormData) {
  const selected = Object.values(FirstAssignmentPosition).find(
    (p) => p === field(data, "position"),
  );
  if (!selected) throw new Error("position");
  return selected;
}
export function registration(data: FormData): CreateStaffRequest {
  const optional = Object.fromEntries(
    [...identifiers, "phone"].flatMap((k) => (field(data, k) ? [[k, field(data, k)]] : [])),
  );
  return {
    ...optional,
    fullName: field(data, "fullName"),
    gender: field(data, "gender") === "female" ? "female" : "male",
    assignment: { position: position(data), startsOn: field(data, "startsOn") },
  };
}
export function staffProblem(error: unknown) {
  if (error instanceof ApiError) {
    switch (error.type?.split("/").pop()) {
      case "staff-exists":
        return m.staff_exists();
      case "assignment-exists":
        return m.staff_duplicate();
      case "no-staff-match":
        return m.staff_missing();
      case "match-token-invalid":
        return m.staff_expired();
      case "assignment-ended":
      case "version-conflict":
        return m.staff_stale();
    }
    if (error.status === 403) return m.period_denied();
    if (error.status === 422) return m.period_invalid();
  }
  return m.period_error();
}
