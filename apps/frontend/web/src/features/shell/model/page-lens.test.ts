import { describe, expect, it } from "vitest";

import type { Lens } from "./catalogue";
import type { Access } from "./lenses";
import { pageLens } from "./page-lens";

const operator: Access = { roles: ["operator"], readOnly: false, permissions: [] };
const principal: Access = { ...operator, roles: ["principal"] };
const both: Lens[] = ["kelola", "pantau"];

describe("pageLens", () => {
  it.each([
    ["the lens in the URL", "pantau", both, operator, "pantau"],
    ["the default without one", null, both, operator, "kelola"],
    ["Pantau first for a leader", null, both, principal, "pantau"],
    ["the default for a lens the person lacks", "kelas", both, operator, "kelola"],
    ["the default for an unknown value", "admin", both, operator, "kelola"],
    ["nothing without a lens", "kelola", [], operator, undefined],
  ] as const)("%s", (_, requested, lenses, access, lens) => {
    expect(pageLens(requested, lenses, access)).toBe(lens);
  });
});
