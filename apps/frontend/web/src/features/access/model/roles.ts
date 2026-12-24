import type { MembershipRolesItem } from "@cendekia/api-client/access";
import { m } from "@cendekia/i18n/messages";

/** A role a membership holds. `console_staff` is Cendekia's own team and never appears in a school's list. */
export type MemberRole = MembershipRolesItem;

/** What one role means for the person reading the list: its name, what it can do and where. */
export type RoleInfo = {
  key: MemberRole;
  name: () => string;
  summary: () => string;
  scope: () => string;
  /** The role only reads, so its holder sees "Hanya lihat" next to the name. */
  readOnly: boolean;
};

/** Every role a school sees, highest first (spec 0005 UX-001): the order the hierarchy panel and the chips follow. */
export const roleHierarchy: readonly RoleInfo[] = [
  {
    key: "foundation_board",
    name: m.access_role_foundation_board,
    summary: m.access_role_foundation_board_summary,
    scope: m.access_role_foundation_board_scope,
    readOnly: true,
  },
  {
    key: "principal",
    name: m.access_role_principal,
    summary: m.access_role_principal_summary,
    scope: m.access_role_principal_scope,
    readOnly: false,
  },
  {
    key: "operator",
    name: m.access_role_operator,
    summary: m.access_role_operator_summary,
    scope: m.access_role_operator_scope,
    readOnly: false,
  },
  {
    key: "treasurer",
    name: m.access_role_treasurer,
    summary: m.access_role_treasurer_summary,
    scope: m.access_role_treasurer_scope,
    readOnly: false,
  },
  {
    key: "teller",
    name: m.access_role_teller,
    summary: m.access_role_teller_summary,
    scope: m.access_role_teller_scope,
    readOnly: false,
  },
  {
    key: "homeroom_teacher",
    name: m.access_role_homeroom_teacher,
    summary: m.access_role_homeroom_teacher_summary,
    scope: m.access_role_homeroom_teacher_scope,
    readOnly: false,
  },
  {
    key: "teacher",
    name: m.access_role_teacher,
    summary: m.access_role_teacher_summary,
    scope: m.access_role_teacher_scope,
    readOnly: false,
  },
  {
    key: "guardian",
    name: m.access_role_guardian,
    summary: m.access_role_guardian_summary,
    scope: m.access_role_guardian_scope,
    readOnly: false,
  },
];

const rank = new Map<string, number>(roleHierarchy.map((role, index) => [role.key, index]));

const place = (role: string) => rank.get(role) ?? roleHierarchy.length;

/** The role's info, or null for one a school never lists. */
export function roleInfo(key: string): RoleInfo | null {
  return roleHierarchy.find((role) => role.key === key) ?? null;
}

/** Roles ordered highest first; a role outside the hierarchy goes last. */
export function sortRoles<T extends string>(roles: readonly T[]): T[] {
  return roles.toSorted((a, b) => place(a) - place(b));
}

/** Roles a membership may hold: the ones `updateMembership` accepts (never the board, guardian or console). */
const membershipRoles: readonly MemberRole[] = [
  "principal",
  "operator",
  "treasurer",
  "teller",
  "homeroom_teacher",
  "teacher",
];
const operatorGrants: readonly MemberRole[] = [
  "operator",
  "treasurer",
  "teller",
  "homeroom_teacher",
  "teacher",
];

/**
 * The roles the caller may give (spec 0005 FR-013): an operator gives operator, bendahara, petugas kas, wali
 * kelas and guru mapel; a principal also gives principal. Anyone else gives none. The server
 * still decides; this only keeps the picker to what it will accept.
 */
export function grantableRoles(callerRoles: readonly string[]): MemberRole[] {
  if (callerRoles.includes("principal")) return sortRoles(membershipRoles);
  if (callerRoles.includes("operator")) return sortRoles(operatorGrants);
  return [];
}

/**
 * Whether the caller may change this member's roles from the list: the member is not the caller (FR-014), is still
 * active, and holds only roles the caller may give, so a principal's roles stay with a principal.
 */
export function canChangeRoles(
  member: { accountId: string; roles: readonly string[]; active: boolean },
  selfId: string | null,
  grantable: readonly MemberRole[],
): boolean {
  if (!member.active || member.accountId === selfId) return false;
  return (
    member.roles.length > 0 &&
    member.roles.every((role) => (grantable as readonly string[]).includes(role))
  );
}

/** Whether the caller may take this member's access away: not their own, and the member is still active. */
export function canRevoke(
  member: { accountId: string; active: boolean },
  selfId: string | null,
): boolean {
  return member.active && member.accountId !== selfId;
}
