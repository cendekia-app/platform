import type { GuardianAccess, StudentAccess } from "@cendekia/api-client/auth";
import type { GuardianLink } from "@cendekia/api-client/people";
import { expect, it } from "vitest";

import { accessStep, childSights, studentStep } from "./portal-access";

const access = (patch: Partial<GuardianAccess> = {}): GuardianAccess => ({
  guardianId: "g",
  pinSet: true,
  children: [{ id: "a", fullName: "A" }],
  ...patch,
});
const link = (studentId: string, patch: Partial<GuardianLink> = {}) =>
  ({ studentId, studentName: studentId, authorityStatus: "verified", ...patch }) as GuardianLink;

it("names the first thing missing for each child linked now", () => {
  const rows = childSights(
    [
      link("a"),
      link("b"),
      link("c", { authorityStatus: "expired" }),
      link("d", { endedAt: "2026-12-01T00:00:00Z" }),
    ],
    access(),
  );
  expect(rows.map((row) => [row.id, row.sight])).toEqual([
    ["a", "visible"],
    ["b", "unasked"],
    ["c", "unverified"],
  ]);
});

it("offers an invitation only when the server would accept one", () => {
  const invitation = {
    id: "i",
    guardianId: "g",
    maskedEmail: "w***@example.test",
    expiresAt: "2027-01-01T00:00:00Z",
    createdAt: "2026-12-24T00:00:00Z",
  };
  expect(accessStep(access())).toBe("ready");
  expect(accessStep(access({ pinSet: false }))).toBe("blocked");
  expect(accessStep(access({ children: [] }))).toBe("blocked");
  expect(accessStep(access({ invitation: { ...invitation, status: "pending" } }))).toBe("invited");
  expect(accessStep(access({ invitation: { ...invitation, status: "expired" } }))).toBe("ready");
  expect(
    accessStep(access({ link: { id: "l", guardianId: "g", linkedAt: "2026-12-24T00:00:00Z" } })),
  ).toBe("linked");
});

it("invites a student only while nothing is missing", () => {
  const student = (patch: Partial<StudentAccess> = {}): StudentAccess => ({
    studentId: "s",
    standing: "ready",
    ...patch,
  });
  const linked = { id: "l", studentId: "s", linkedAt: "2026-12-24T00:00:00Z" };
  expect(studentStep(student())).toBe("ready");
  expect(studentStep(student({ standing: "consent_missing" }))).toBe("blocked");
  expect(studentStep(student({ link: linked }))).toBe("linked");
  // A withdrawn consent closes the account and leaves the link, which the office may still end.
  expect(studentStep(student({ link: linked, standing: "consent_missing" }))).toBe("linked");
});
