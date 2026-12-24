import { m } from "@cendekia/i18n/messages";

import type { RoleKey } from "./lenses";

const roleName: Record<RoleKey, () => string> = {
  superadmin: m.role_superadmin,
  operator: m.role_operator,
  treasurer: m.role_treasurer,
  teller: m.role_teller,
  homeroom_teacher: m.role_homeroom_teacher,
  teacher: m.role_teacher,
  principal: m.role_principal,
  foundation_board: m.role_foundation_board,
  guardian: m.role_guardian,
  console_staff: m.role_console_staff,
};

/**
 * The role line under the person's name: the short name of their first role and, when they hold more, how many
 * ("Bendahara · 2 peran"). Empty when the role is not known yet.
 */
export function roleLabel(roles: readonly RoleKey[]): string {
  const [first] = roles;
  if (!first) return "";
  const name = roleName[first]();
  return roles.length > 1 ? `${name} · ${m.shell_role_count({ count: roles.length })}` : name;
}
