import {
  getGuardianAccess,
  inviteGuardian,
  revokeGuardianAccess,
  revokeGuardianInvitation,
} from "@cendekia/api-client/auth";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });

export async function portalAccess(unit: string, guardian: string) {
  const result = await getGuardianAccess(guardian, scope(unit));
  if (result.status !== 200) throw new Error("getGuardianAccess");
  return result.data;
}

export async function invite(unit: string, guardian: string, email: string, key: string) {
  await inviteGuardian(
    { guardianId: guardian, email },
    { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
  );
}

export async function cancelInvitation(unit: string, invitation: string) {
  await revokeGuardianInvitation(invitation, scope(unit));
}

export async function endAccess(unit: string, link: string) {
  await revokeGuardianAccess(link, scope(unit));
}
