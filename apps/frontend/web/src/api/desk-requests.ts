import type { Deduction, Withdrawal } from "@cendekia/api-client/finance";
import { listStudentGuardians } from "@cendekia/api-client/people";

import type { DeskStatus, Guardian } from "~/components/desk/desk-request";

import { readAll } from "./savings-accounts";

export const json = (unit: string) => ({
  headers: { "X-Unit-ID": unit, Accept: "application/json" },
});

export const unitOf = (headers: Record<string, string>) => headers["X-Unit-ID"] ?? "";

export async function ok<T>(result: Promise<{ status: number; data: unknown }>): Promise<T> {
  const response = await result;
  if (response.status !== 200 && response.status !== 201) throw new Error("Request failed");
  return response.data as T;
}

/** Display facts are optional: a recorded write must not look failed because one could not be read. */
export const orNone = <T>(read: Promise<T[]>): Promise<T[]> => read.catch(() => []);

export const deskStatus: Record<(Withdrawal | Deduction)["status"], DeskStatus> = {
  pending_approval: "pending",
  approved: "approved",
  declined: "declined",
  expired: "expired",
  cancelled: "cancelled",
};

export async function readGuardians(unit: string, studentId: string): Promise<Guardian[]> {
  const links = await readAll<{
    guardianId: string;
    guardianName?: string;
    authorityStatus?: string;
    endedAt?: string;
  }>((page) => listStudentGuardians(studentId, page, json(unit)));
  return links
    .filter(
      (link) => !link.endedAt && (!link.authorityStatus || link.authorityStatus === "verified"),
    )
    .map((link) => ({
      id: link.guardianId,
      name: link.guardianName ?? "",
      authorityKnown: link.authorityStatus === "verified",
    }));
}
