import { acceptGuardianInvitation, inspectGuardianInvitation } from "@cendekia/api-client/auth";

const fresh = { cache: "no-store" as const };

export async function inspectInvitation(token: string) {
  const result = await inspectGuardianInvitation({
    ...fresh,
    headers: { "X-Invitation-Token": token },
  });
  if (result.status !== 200) throw new Error("inspectGuardianInvitation");
  return result.data;
}

/** The PIN lives in this one request; nothing here keeps, logs or caches it. */
export async function acceptInvitation(token: string, pin: string) {
  await acceptGuardianInvitation({ token, pin }, fresh);
}
