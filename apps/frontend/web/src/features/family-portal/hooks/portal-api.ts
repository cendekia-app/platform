import {
  acceptGuardianInvitation,
  acceptStudentInvitation,
  inspectGuardianInvitation,
  inspectStudentInvitation,
} from "@cendekia/api-client/auth";

export type Invited = "guardian" | "student";

const fresh = { cache: "no-store" as const };

const inspect = { guardian: inspectGuardianInvitation, student: inspectStudentInvitation };

export async function inspectInvitation(who: Invited, token: string) {
  const result = await inspect[who]({
    ...fresh,
    headers: { "X-Invitation-Token": token },
  });
  if (result.status !== 200) throw new Error("inspectInvitation");
  return result.data;
}

/** The PIN or the date of birth lives in this one request; nothing here keeps, logs or caches it. */
export async function acceptInvitation(who: Invited, token: string, proof: string) {
  if (who === "guardian") await acceptGuardianInvitation({ token, pin: proof }, fresh);
  else await acceptStudentInvitation({ token, birthDate: proof }, fresh);
}
