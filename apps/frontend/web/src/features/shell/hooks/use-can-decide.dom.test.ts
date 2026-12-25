import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { Access } from "../model/lenses";
import { useCanDecide } from "./use-can-act";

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
});
