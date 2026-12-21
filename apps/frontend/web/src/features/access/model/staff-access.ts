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
