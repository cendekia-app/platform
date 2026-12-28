export function eligible(
  staff: { id: string; positions: string[] },
  accounts: { staffId?: string }[],
  invites: { staffId: string; status: string }[],
) {
  return (
    staff.positions.length > 0 &&
    !accounts.some((a) => a.staffId === staff.id) &&
    !invites.some((i) => i.staffId === staff.id && i.status === "pending")
  );
}
export function protectedAccount(
  id: string,
  self: string | null,
  members: { accountId: string; roles: string[]; active: boolean }[],
) {
  const operators = members.filter((member) => member.active && member.roles.includes("operator"));
  return !self || self === id || (operators.length === 1 && operators[0]?.accountId === id);
}

/** What the caller's permissions let them do with staff accounts and invitations. */
export type StaffRights = {
  accountsAllowed: boolean;
  invitesAllowed: boolean;
  invite: boolean;
  reset: boolean;
  enable: boolean;
  disable: boolean;
  resend: boolean;
  revoke: boolean;
};
export type StaffChangeKind = "resend" | "revoke" | "reset" | "disable" | "enable";
export type StaffChange = { kind: StaffChangeKind; id: string; version: number; name: string };

/** What the caller may do to this account: nothing to their own, and never switch off the unit's last operator. */
export function staffChanges(
  account: { id: string; status: string },
  rights: Pick<StaffRights, "reset" | "enable" | "disable">,
  self: string | null,
  members: Parameters<typeof protectedAccount>[2],
): StaffChangeKind[] {
  if (!self || self === account.id) return [];
  if (account.status !== "active") return rights.enable ? ["enable"] : [];
  const kinds: StaffChangeKind[] = [];
  if (rights.reset) kinds.push("reset");
  if (rights.disable && !protectedAccount(account.id, self, members)) kinds.push("disable");
  return kinds;
}

/** A plausible address; the invitation itself proves it is right. */
export const isEmail = (value: string) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);
