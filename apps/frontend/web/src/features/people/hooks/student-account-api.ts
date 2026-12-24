import {
  getStudentAccess,
  inviteStudent,
  revokeStudentAccess,
  revokeStudentInvitation,
} from "@cendekia/api-client/auth";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });

export async function studentAccess(unit: string, student: string) {
  const result = await getStudentAccess(student, scope(unit));
  if (result.status !== 200) throw new Error("getStudentAccess");
  return result.data;
}

export async function invite(unit: string, student: string, email: string, key: string) {
  await inviteStudent(
    { studentId: student, email },
    { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
  );
}

export async function cancelInvitation(unit: string, invitation: string) {
  await revokeStudentInvitation(invitation, scope(unit));
}

export async function endAccess(unit: string, link: string) {
  await revokeStudentAccess(link, scope(unit));
}
