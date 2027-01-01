import { describe, expect, it } from "vitest";

import { findFeature } from "./catalogue";
import { type Access, canAct, defaultLens, lensesFor } from "./lenses";

const feature = (route: string) => {
  const found = findFeature(route);
  if (!found) throw new Error(`no feature at ${route}`);
  return found.feature;
};
const accounts = feature("/savings/accounts"); // finance.account, Kelola and Pantau
const classDeposits = feature("/finance/savings"); // finance.deposit, Kelola and Kelas
const privacy = feature("/integration/privacy"); // privacy.notice, read by every role
const inbox = feature("/messaging/inbox"); // communication.thread, Pribadi

const treasurer: Access = {
  roles: ["treasurer"],
  readOnly: false,
  permissions: [
    { key: "finance.account.read", relation: "all" },
    { key: "finance.account.update_status", relation: "all" },
    { key: "finance.deposit.create", relation: "all" },
  ],
};
const principal: Access = {
  roles: ["principal"],
  readOnly: false,
  permissions: [
    { key: "finance.account.read", relation: "all" },
    { key: "finance.account.update_status", relation: "all" },
  ],
};
const board: Access = {
  roles: ["foundation_board"],
  readOnly: true,
  permissions: [
    { key: "finance.account.read", relation: "all" },
    { key: "finance.account.update_status", relation: "all" },
  ],
};
const homeroom: Access = {
  roles: ["homeroom_teacher"],
  readOnly: false,
  permissions: [
    { key: "finance.account.read", relation: "own" },
    { key: "finance.deposit.create", relation: "own" },
    { key: "privacy.notice.read", relation: "all" },
  ],
};
const guardian: Access = {
  roles: ["guardian"],
  readOnly: false,
  permissions: [{ key: "communication.thread.read", relation: "own" }],
};
const teller: Access = {
  roles: ["teller"],
  readOnly: false,
  permissions: [{ key: "finance.deposit.create", relation: "all" }],
};

describe("lensesFor", () => {
  it.each([
    ["a treasurer manages accounts", accounts, treasurer, ["kelola"]],
    [
      "a principal may manage accounts but oversees them too",
      accounts,
      principal,
      ["kelola", "pantau"],
    ],
    ["the board only oversees, whatever its roles hold", accounts, board, ["pantau"]],
    ["a homeroom teacher deposits for their class", classDeposits, homeroom, ["kelas"]],
    ["a teller deposits for any student", classDeposits, teller, ["kelola"]],
    ["a guardian reads their own messages", inbox, guardian, ["pribadi"]],
    ["a lens the feature does not offer is dropped", accounts, guardian, []],
    [
      "a teacher reads the privacy notice, whose writes are other permissions",
      privacy,
      homeroom,
      ["pantau"],
    ],
    ["a person without the resource gets no lens", inbox, treasurer, []],
  ])("%s", (_, f, access, lenses) => {
    expect(lensesFor(f, access)).toEqual(lenses);
  });
});

describe("defaultLens", () => {
  it("opens a leader's page in Pantau and anyone else's in the first lens", () => {
    expect(defaultLens(["kelola", "pantau"], principal)).toBe("pantau");
    expect(defaultLens(["kelola", "kelas"], treasurer)).toBe("kelola");
    expect(defaultLens([], treasurer)).toBeUndefined();
  });
});

describe("canAct", () => {
  const active = "active" as const;

  it("AC-008: a person whose only lens is Pantau sees no write action", () => {
    expect(lensesFor(accounts, board)).toEqual(["pantau"]);
    for (const { key } of board.permissions) {
      expect(canAct(key, "pantau", { access: board, state: active })).toBe(false);
    }
  });

  it("renders no write action in Pantau, even for a principal who holds it", () => {
    expect(
      canAct("finance.account.update_status", "kelola", { access: principal, state: active }),
    ).toBe(true);
    expect(
      canAct("finance.account.update_status", "pantau", { access: principal, state: active }),
    ).toBe(false);
  });

  it.each([
    [
      "Kelola with the permission over every record",
      "finance.account.update_status",
      "kelola" as const,
      treasurer,
      active,
      true,
    ],
    [
      "Kelola with only the person's own records",
      "finance.deposit.create",
      "kelola" as const,
      homeroom,
      active,
      false,
    ],
    [
      "Kelas with the person's own records",
      "finance.deposit.create",
      "kelas" as const,
      homeroom,
      active,
      true,
    ],
    [
      "a permission the person does not hold",
      "finance.account.create",
      "kelola" as const,
      treasurer,
      active,
      false,
    ],
    [
      "a read permission, which is no action",
      "finance.account.read",
      "kelola" as const,
      treasurer,
      active,
      false,
    ],
    [
      "a lapsed module",
      "finance.account.update_status",
      "kelola" as const,
      treasurer,
      "read_only" as const,
      false,
    ],
    [
      "a read-only membership",
      "finance.account.update_status",
      "kelola" as const,
      board,
      active,
      false,
    ],
  ])("%s", (_, permission, lens, access, state, allowed) => {
    expect(canAct(permission, lens, { access, state })).toBe(allowed);
  });
});

it("offers custody management for related grants and keeps oversight read-only", () => {
  const custody = feature("/savings/custody");
  const access: Access = {
    roles: ["principal"],
    readOnly: false,
    permissions: [
      { key: "finance.custody.read", relation: "all" },
      { key: "finance.bank_account.create", relation: "all" },
    ],
  };
  expect(
    lensesFor(custody, {
      ...access,
      permissions: [{ key: "finance.custody.create", relation: "all" }],
    }),
  ).toEqual([]);
  expect(lensesFor(custody, access)).toEqual(["kelola", "pantau"]);
  expect(lensesFor(custody, { ...access, readOnly: true })).toEqual(["pantau"]);
  expect(lensesFor(custody, { ...access, permissions: access.permissions.slice(1) })).toEqual([]);
});

const held = (roles: Access["roles"], ...keys: string[]): Access => ({
  roles,
  readOnly: false,
  permissions: keys.map((key) => ({
    key,
    relation: roles.includes("homeroom_teacher") ? "own" : "all",
  })),
});

describe("the class ledger, where deposits are put right (spec 0001 FR-018, FR-019)", () => {
  const ledger = feature("/class-savings/history");
  it.each([
    ["treasurer", "create", ["kelola"]],
    ["homeroom_teacher", "create", ["kelas"]],
    ["principal", "approve", ["kelola", "pantau"]],
  ] as const)("opens for the %s, who may %s a correction", (role, action, lenses) => {
    const access = held([role], "finance.correction.read", `finance.correction.${action}`);
    expect(lensesFor(ledger, access)).toEqual(lenses);
  });
  it("opens read-only for the board", () => {
    expect(lensesFor(ledger, held(["foundation_board"], "finance.correction.read"))).toEqual([
      "pantau",
    ]);
  });
});

it("opens attendance for an operator, who only reads the semester recap there", () => {
  const attendance = feature("/attendance/students");
  const operator = held(["operator"], "attendance.semester_recap.read");
  expect(lensesFor(attendance, operator)).toEqual(["pantau"]);
  expect(lensesFor(attendance, held(["operator"], "attendance.export.read"))).toEqual([]);
  expect(
    canAct("attendance.register.create", "pantau", { access: operator, state: "active" }),
  ).toBe(false);
});

it("opens the weekly report for the principal, who only ever reads it", () => {
  const reader: Access = {
    roles: ["principal"],
    readOnly: false,
    permissions: [{ key: "finance.weekly_report.read", relation: "all" }],
  };
  const weekly = feature("/bookkeeping/weekly");
  expect(lensesFor(weekly, reader)).toEqual(["pantau"]);
  expect(
    lensesFor(weekly, held(["treasurer"], "finance.report.read", "finance.reconciliation.read")),
  ).toEqual([]);
});
