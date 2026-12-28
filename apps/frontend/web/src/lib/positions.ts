import type { FirstAssignmentPosition } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

/** What somebody does at the school. */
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

const names = new Map<string, () => string>(Object.entries(positions));
export const positionName = (code: string) => names.get(code)?.() ?? code;
