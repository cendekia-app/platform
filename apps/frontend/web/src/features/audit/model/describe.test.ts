import type { AuditEntry, SensitiveRead } from "@cendekia/api-client/audit";
import { actionName } from "@cendekia/i18n/audit";
import { describe, expect, it } from "vitest";

import { changeSummary, openedData, shownChanges, supportUntil, whoDid } from "./describe";
import { exportDays } from "./export-period";
import { schoolActions } from "./filter";

const people = [{ id: "a1", name: "Siti Contoh" }];
const policy = {
  label: () => "Batas penarikan",
  value: (value: unknown) => `Rp${(value as { amount: number }).amount}`,
};
const entry = (part: Partial<AuditEntry>): AuditEntry => ({
  id: "e1",
  seq: 1,
  action: "finance.handover.count",
  actorKind: "staff",
  changes: [],
  hash: "00",
  occurredAt: "2027-01-12T02:14:00Z",
  targetType: "finance.handover",
  ...part,
});
const read = (part: Partial<SensitiveRead>): SensitiveRead => ({
  id: "r1",
  actorKind: "console",
  occurredAt: "2027-01-12T03:00:00Z",
  operation: "listStudents",
  purpose: "support",
  targetType: "people.student",
  targetCount: 20,
  ...part,
});

const proposal = (changes: AuditEntry["changes"]) =>
  changeSummary(
    entry({ action: "setting.policy.propose", note: "finance.withdrawal_max_amount", changes }),
    policy,
  );

describe("who did it", () => {
  it("names the account's owner with the role they acted in", () => {
    expect(whoDid(entry({ actorSubject: "a1", role: "treasurer" }), people)).toEqual({
      name: "Siti Contoh",
      role: "Bendahara",
    });
  });
  it("names every role that allowed a read together", () => {
    const together = entry({ actorSubject: "a1", role: "teller,homeroom_teacher" });
    expect(whoDid(together, people).role).toBe("Petugas kas, Wali kelas");
  });
  it("falls back to the role, once, for an account without a name", () => {
    expect(whoDid(entry({ actorSubject: "a2", role: "principal" }), people)).toEqual({
      name: "Kepala sekolah",
      role: undefined,
    });
  });
  it("never gives Cendekia or the system a person's name", () => {
    expect(whoDid(entry({ actorKind: "console", actorSubject: "a1" }), people).name).toBe(
      "Tim Cendekia",
    );
    expect(whoDid(entry({ actorKind: "system" }), people).name).toBe("Sistem");
    expect(
      whoDid(entry({ actorKind: "system", actorSubject: "system:applicant" }), people).name,
    ).toBe("Keluarga pendaftar");
  });
});

describe("what changed", () => {
  it("says the first change and counts the rest, without the version", () => {
    const changes = [
      { field: "version", old: 1, new: 2, secret: false },
      { field: "status", old: "open", new: "counted", secret: false },
      { field: "nik", secret: true },
    ];
    expect(changeSummary(entry({ changes }), policy)).toBe(
      "Status: Terbuka menjadi Dihitung, dan 1 lainnya",
    );
  });
  it("only says that a hidden value changed, or was filled in", () => {
    const changes = [{ field: "nik", old: "3201", new: "3202", secret: true }];
    expect(changeSummary(entry({ changes }), policy)).toBe("NIK diubah");
    expect(changeSummary(entry({ action: "people.student.create", changes }), policy)).toBe(
      "NIK diisi",
    );
    expect(JSON.stringify(shownChanges(entry({ changes }), policy))).not.toContain("320");
  });
  it("leaves out a side without a value", () => {
    const changes = [{ field: "status", old: "", new: "open", secret: false }];
    expect(changeSummary(entry({ changes }), policy)).toBe("Status: Terbuka");
  });
  it("names a new record before its details", () => {
    const changes = [
      { field: "archived", new: "false", secret: false },
      { field: "label", new: "4D", secret: false },
    ];
    expect(changeSummary(entry({ changes }), policy)).toBe("Nama: 4D, dan 1 lainnya");
  });
  it("writes a policy, recorded part by part, the way the settings screens do", () => {
    expect(
      proposal([
        { field: "effectiveFrom", new: "2027-01-12", secret: false },
        { field: "value.amount", old: 200, new: 300, secret: false },
      ]),
    ).toBe("Batas penarikan: Rp200 menjadi Rp300, dan 1 lainnya");
    expect(proposal([{ field: "value.choices[1]", new: "email", secret: false }])).toBe(
      "Batas penarikan diubah",
    );
  });
  it("has nothing to add for an entry without changes", () => {
    expect(changeSummary(entry({}), policy)).toBeUndefined();
  });
});

describe("reads", () => {
  const grants = [
    { startsAt: "2027-01-10T00:00:00Z", expiresAt: "2027-01-10T04:00:00Z" },
    {
      startsAt: "2027-01-12T02:00:00Z",
      expiresAt: "2027-01-12T06:00:00Z",
      revokedAt: "2027-01-12T04:00:00Z",
    },
  ];
  it("tells until when the support access behind a read ran", () => {
    expect(supportUntil(read({}), grants)?.toISOString()).toBe("2027-01-12T04:00:00.000Z");
    expect(supportUntil(read({ occurredAt: "2027-01-12T05:00:00Z" }), grants)).toBeUndefined();
    expect(supportUntil(read({ purpose: "view" }), grants)).toBeUndefined();
  });
  it("names what was opened and never shows a code", () => {
    expect(openedData(read({}))).toBe("Data murid");
    expect(openedData(read({ targetType: "new.thing" }))).toBe("Data pribadi");
  });
});

it("has words for every kind of work in the filter", () => {
  expect(schoolActions.filter((action) => actionName(action) === action)).toEqual([]);
});

it("counts both ends of an export period", () => {
  expect(exportDays("2027-01-01", "2027-01-01")).toBe(1);
  expect(exportDays("2027-01-01", "2028-01-01")).toBe(366);
});
