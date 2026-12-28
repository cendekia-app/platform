import {
  listGuardianContacts,
  listGuardianMessages,
  listGuardianThreads,
  markGuardianMessagesSeen,
  sendGuardianMessage,
  type GuardianContactList,
  type GuardianMessage,
  type GuardianMessagePage,
  type GuardianThread,
  type GuardianThreadList,
} from "@cendekia/api-client/communication";
import { type EnrolmentPage, listEnrolments } from "@cendekia/api-client/roster";

import { json, ok } from "~/api/desk-requests";
import type { Found } from "~/components/directory/person-picker";

/** A conversation is one guardian and one child; the server checks on every request that it still exists. */
export type Talk = Pick<
  GuardianThread,
  "studentId" | "studentName" | "guardianId" | "guardianName"
> & { classGroupName?: string };

const between = ({ studentId, guardianId }: Talk) => ({ studentId, guardianId });

export const keys = {
  all: (unit: string) => ["conversations", unit],
  list: (unit: string) => ["conversations", unit, "list"],
  one: (unit: string, { studentId, guardianId }: Talk) => [
    "conversations",
    unit,
    "one",
    studentId,
    guardianId,
  ],
  contacts: (unit: string, student: string) => ["conversations", unit, "contacts", student],
};

export const conversationsApi = {
  list: (unit: string) => ok<GuardianThreadList>(listGuardianThreads(json(unit))),
  /** Finds children by name or NIS in the classes the teacher leads; one enrolled in two semesters shows once. */
  children: async (unit: string, q: string): Promise<Found[]> => {
    const { items } = await ok<EnrolmentPage>(
      listEnrolments({ q, status: "active", limit: 20 }, json(unit)),
    );
    const found = items.map((row) => [
      row.studentId,
      { id: row.studentId, name: row.studentName, note: row.studentNis },
    ]);
    return Object.values(Object.fromEntries(found) as Record<string, Found>);
  },
  contacts: (unit: string, studentId: string) =>
    ok<GuardianContactList>(listGuardianContacts({ studentId }, json(unit))),
  messages: (unit: string, talk: Talk, cursor?: string) =>
    ok<GuardianMessagePage>(
      listGuardianMessages(
        { ...between(talk), limit: 20, ...(cursor ? { cursor } : {}) },
        json(unit),
      ),
    ),
  send: (unit: string, talk: Talk, key: string, body: string) =>
    ok<GuardianMessage>(
      sendGuardianMessage(
        { ...between(talk), body },
        { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
      ),
    ),
  showed: (unit: string, talk: Talk, until: string) =>
    markGuardianMessagesSeen({ ...between(talk), until }, json(unit)),
};

/** The conversations with something the teacher has not opened, for Tugas. */
export async function newConversations(unit: string) {
  const { items } = await conversationsApi.list(unit);
  return { items: items.filter((thread) => thread.new) };
}
