import {
  acceptIncomingTransfer,
  declineIncomingTransfer,
  getIncomingTransfer,
  graduateStudent,
  listIncomingTransfers,
  listStudentStatusHistory,
  listTransferUnits,
  reinstateStudent,
  revealStudentNik,
  transferStudentOut,
  withdrawStudent,
  type AcceptTransferRequest,
  type IncomingTransfer,
  type IncomingTransferSummaryStatus,
  type Student,
} from "@cendekia/api-client/people";
import { listStudentClassHistory } from "@cendekia/api-client/roster";

import { allPages } from "~/api/all-pages";

import type { StatusChange } from "../model/student-status";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });
const versioned = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": '"' + version + '"' },
});

export const statusHistory = (unit: string, id: string) =>
  allPages(async (cursor) => {
    const result = await listStudentStatusHistory(id, { cursor, limit: 100 }, scope(unit));
    if (result.status !== 200) throw new Error("listStudentStatusHistory");
    return result.data;
  });

export const classHistory = (unit: string, id: string) =>
  allPages(async (cursor) => {
    const result = await listStudentClassHistory(id, { cursor, limit: 100 }, scope(unit));
    if (result.status !== 200) throw new Error("listStudentClassHistory");
    return result.data;
  });

/** Every call is a separate audited read. */
export async function revealNik(unit: string, id: string) {
  const result = await revealStudentNik(id, scope(unit));
  if (result.status !== 200) throw new Error("revealStudentNik");
  return result.data.nik;
}

export async function transferUnits(unit: string) {
  const result = await listTransferUnits(scope(unit));
  if (result.status !== 200) throw new Error("listTransferUnits");
  return result.data.items;
}

export async function changeStatus(unit: string, student: Student, change: StatusChange) {
  const options = versioned(unit, student.version);
  switch (change.kind) {
    case "transfer":
      await transferStudentOut(student.id, change.body, options);
      break;
    case "graduate":
      await graduateStudent(student.id, change.body, options);
      break;
    case "withdraw":
      await withdrawStudent(student.id, change.body, options);
      break;
    case "reinstate":
      await reinstateStudent(student.id, change.body, options);
      break;
  }
}

export async function offers(unit: string, status: IncomingTransferSummaryStatus, cursor?: string) {
  const result = await listIncomingTransfers({ status, cursor, limit: 20 }, scope(unit));
  if (result.status !== 200) throw new Error("listIncomingTransfers");
  return result.data;
}

export async function offer(unit: string, id: string) {
  const result = await getIncomingTransfer(id, scope(unit));
  if (result.status !== 200) throw new Error("getIncomingTransfer");
  return result.data;
}

export type Decision =
  | { accept: true; body: AcceptTransferRequest }
  | { accept: false; body: { reason: string } };

export async function decide(unit: string, row: IncomingTransfer, key: string, d: Decision) {
  if (d.accept)
    await acceptIncomingTransfer(row.id, d.body, {
      headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
    });
  else await declineIncomingTransfer(row.id, d.body, versioned(unit, row.version));
}
