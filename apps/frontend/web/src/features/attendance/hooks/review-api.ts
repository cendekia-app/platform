import {
  createAttendanceCorrectionRequest,
  decideAttendanceCorrectionRequest,
  listAttendanceCorrectionRequests,
  listAttendanceHeldRegisters,
  listAttendanceRecapClasses,
  listAttendanceSemesterRecaps,
  listFoundationAttendanceMonthlyReports,
  type Decision,
  type Proposal,
} from "@cendekia/api-client/attendance";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });

export async function semesterRecap(
  unit: string,
  semesterId: string,
  classGroupId: string,
  purpose: "view" | "export" = "view",
) {
  const result = await listAttendanceSemesterRecaps(
    { semesterId, classGroupId, purpose },
    scope(unit),
  );
  if (result.status !== 200) throw new Error("listAttendanceSemesterRecaps");
  return result.data;
}
export async function recapClasses(unit: string, semesterId: string) {
  const result = await listAttendanceRecapClasses({ semesterId }, scope(unit));
  if (result.status !== 200) throw new Error("listAttendanceRecapClasses");
  return result.data;
}
export async function heldRegisters(unit: string, semesterId: string) {
  const result = await listAttendanceHeldRegisters({ semesterId }, scope(unit));
  if (result.status !== 200) throw new Error("listAttendanceHeldRegisters");
  return result.data;
}
export async function pendingRequests(unit: string, cursor?: string) {
  const result = await listAttendanceCorrectionRequests(
    { status: "pending", limit: 200, cursor },
    scope(unit),
  );
  if (result.status !== 200) throw new Error("listAttendanceCorrectionRequests");
  return result.data;
}
export async function coverage(foundation: string, month: string) {
  const result = await listFoundationAttendanceMonthlyReports(
    { month },
    { cache: "no-store", headers: { "X-Foundation-ID": foundation } },
  );
  if (result.status !== 200) throw new Error("listFoundationAttendanceMonthlyReports");
  return result.data;
}

/** One write on a request. Its key never changes, so a retry can only return the first answer. */
export type Change = { key: string } & (
  | { kind: "propose"; register: { id: string; version: number }; body: Proposal }
  | { kind: "decide"; request: { id: string; version: number }; body: Decision }
);

export async function change(unit: string, command: Change) {
  const headers = (version: number) => ({
    "X-Unit-ID": unit,
    "Idempotency-Key": command.key,
    "If-Match": `"${version}"`,
  });
  const result =
    command.kind === "propose"
      ? await createAttendanceCorrectionRequest(command.register.id, command.body, {
          headers: headers(command.register.version),
        })
      : await decideAttendanceCorrectionRequest(command.request.id, command.body, {
          headers: headers(command.request.version),
        });
  return result.data;
}
