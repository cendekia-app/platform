import { describe, expect, it } from "vitest";

import { canChangeRoles, canRevoke, grantableRoles, roleHierarchy, sortRoles } from "./roles";

describe("roleHierarchy", () => {
  it("lists the roles highest first", () => {
    expect(roleHierarchy.map((role) => role.key)).toEqual([
      "foundation_board",
      "principal",
      "operator",
      "treasurer",
      "teller",
      "homeroom_teacher",
      "guardian",
    ]);
  });

  it("marks only the foundation as view-only", () => {
    expect(roleHierarchy.filter((role) => role.readOnly).map((role) => role.key)).toEqual([
      "foundation_board",
    ]);
  });

  it("sorts a member's roles by the hierarchy and puts unknown roles last", () => {
    expect(sortRoles(["teller", "console_staff", "operator", "principal"])).toEqual([
      "principal",
      "operator",
      "teller",
      "console_staff",
    ]);
  });
});

describe("grantableRoles (spec 0005 FR-013)", () => {
  it.each([
    ["operator", ["operator", "treasurer", "teller", "homeroom_teacher"]],
    ["principal", ["principal", "operator", "treasurer", "teller", "homeroom_teacher"]],
    ["superadmin", ["principal", "operator", "treasurer", "teller", "homeroom_teacher"]],
    ["treasurer", []],
    ["teller", []],
    ["homeroom_teacher", []],
    ["guardian", []],
    ["foundation_board", []],
  ])("a %s may grant %j", (caller, expected) => {
    expect(grantableRoles([caller])).toEqual(expected);
  });

  it("never offers the board, guardian or console roles", () => {
    const all = grantableRoles(["principal", "operator"]);
    expect(all).not.toContain("foundation_board");
    expect(all).not.toContain("guardian");
    expect(all).not.toContain("console_staff");
  });

  it("gives a person with both roles the wider set", () => {
    expect(grantableRoles(["operator", "principal"])).toContain("principal");
  });
});

describe("row actions", () => {
  const operatorGrants = grantableRoles(["operator"]);
  const member = { accountId: "a", roles: ["teller"], active: true };

  it("lets the caller change and revoke another active member", () => {
    expect(canChangeRoles(member, "me", operatorGrants)).toBe(true);
    expect(canRevoke(member, "me")).toBe(true);
  });

  it("gives the caller's own row no actions (FR-014)", () => {
    expect(canChangeRoles({ ...member, accountId: "me" }, "me", operatorGrants)).toBe(false);
    expect(canRevoke({ ...member, accountId: "me" }, "me")).toBe(false);
  });

  it("keeps a principal's roles from an operator but not from a principal", () => {
    const principal = { ...member, roles: ["principal"] };
    expect(canChangeRoles(principal, "me", operatorGrants)).toBe(false);
    expect(canChangeRoles(principal, "me", grantableRoles(["principal"]))).toBe(true);
  });

  it("does not change the roles of the foundation board", () => {
    const board = { ...member, roles: ["foundation_board"] };
    expect(canChangeRoles(board, "me", grantableRoles(["principal"]))).toBe(false);
  });

  it("offers nothing on a deactivated account", () => {
    const gone = { ...member, active: false };
    expect(canChangeRoles(gone, "me", operatorGrants)).toBe(false);
    expect(canRevoke(gone, "me")).toBe(false);
  });
});
