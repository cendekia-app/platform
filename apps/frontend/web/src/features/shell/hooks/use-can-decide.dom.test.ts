import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { Access } from "../model/lenses";
import { useCanDecide, useCanWrite } from "./use-can-act";

const shell = vi.hoisted(() => ({ context: null as unknown }));
vi.mock("./use-shell", () => ({ useShell: () => shell }));

const correction = "finance.correction.approve";
const principal: Access = {
  roles: ["principal"],
  readOnly: false,
  permissions: [{ key: correction, relation: "all" }],
};
const decide = (access: Access | null, state = "active") => {
  shell.context = access && {
    access,
    entitlements: [{ module: "finance", state }],
  };
  return renderHook(() => useCanDecide("/class-savings/history", correction)).result.current;
};

/** Whether the person may decide and write, with the page released or not. */
const at = (enabled: boolean) => {
  shell.context = {
    access: {
      ...principal,
      permissions: [{ key: "finance.purpose.approve", relation: "all" }],
    },
    entitlements: [{ module: "finance", state: "active" }],
    flags: [{ key: "finance.deduction", enabled }],
  };
  return [useCanDecide, useCanWrite].map(
    (use) => renderHook(() => use("/savings/purposes", "finance.purpose.approve")).result.current,
  );
};

describe("useCanDecide", () => {
  beforeEach(() => {
    shell.context = null;
  });
  it("follows the permission, not the lens of the page the request came from", () => {
    expect(decide(principal)).toBe(true);
  });
  it("refuses while loading, for a read-only membership, without the permission and once the module lapsed", () => {
    expect(decide(null)).toBe(false);
    expect(decide({ ...principal, readOnly: true })).toBe(false);
    expect(decide({ ...principal, permissions: [] })).toBe(false);
    expect(decide(principal, "read_only")).toBe(false);
  });
  it("refuses until the page is released for the unit", () => {
    expect(at(true)).toEqual([true, true]);
    expect(at(false)).toEqual([false, false]);
  });
});
