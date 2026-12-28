import {
  createAttendanceCorrection,
  createAttendanceRegister,
  getAttendanceRegisterPreview,
  listAttendanceClasses,
  listAttendanceMonthlyReports,
  type Correction,
  type Submission,
} from "@cendekia/api-client/attendance";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });

export async function classDay(unit: string, day: string | undefined) {
  const result = await listAttendanceClasses({ day }, scope(unit));
  if (result.status !== 200) throw new Error("listAttendanceClasses");
  return result.data;
}
export async function preview(unit: string, classGroup: string, day: string) {
  const result = await getAttendanceRegisterPreview(classGroup, { day }, scope(unit));
  if (result.status !== 200) throw new Error("getAttendanceRegisterPreview");
  return result.data;
}
export async function monthlyReport(unit: string, classGroupId: string, month: string) {
  const result = await listAttendanceMonthlyReports({ classGroupId, month }, scope(unit));
  if (result.status !== 200) throw new Error("listAttendanceMonthlyReports");
  return result.data;
}

/** One submission. Its key and body never change, so a retry can only return the same register. */
export type Command = { key: string; body: Submission } & (
  | { register?: undefined }
  | { register: { id: string; version: number }; reason: Correction["reason"] }
);

export async function send(unit: string, command: Command) {
  const headers = { "X-Unit-ID": unit, "Idempotency-Key": command.key };
  const result = command.register
    ? await createAttendanceCorrection(
        command.register.id,
        { ...command.body, reason: command.reason },
        { headers: { ...headers, "If-Match": `"${command.register.version}"` } },
      )
    : await createAttendanceRegister(command.body, { headers });
  return result.data;
}

/** The classes the caller still has to record today; none on a day without school. */
export async function openRegisters(unit: string) {
  const { calendar, items } = await classDay(unit, undefined);
  return { items: calendar === "open" ? items.filter(({ register }) => !register) : [] };
}
