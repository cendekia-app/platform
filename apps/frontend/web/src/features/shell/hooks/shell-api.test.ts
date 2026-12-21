import { describe, expect, it, vi } from "vitest";

import { navigationFor } from "../model/navigation";
import { routeAccess } from "../model/route-access";
import { authenticatedShell, shellApi } from "./shell-api";

describe("shellApi", () => {
  it("names no unit or person until the workspace is served", async () => {
    expect(await shellApi.getWorkspace()).toEqual({
      foundation: null,
      units: [],
      acrossUnits: false,
      person: null,
      trial: null,
    });
  });

  it("offers no request for a locked system, since nothing can deliver it yet", () => {
    expect(shellApi.requestSystem).toBeNull();
  });

  it("opens only the pages the app had before the shell, and leaves the rest to the real context", async () => {
    const context = await shellApi.getContext(null);
    const pages = navigationFor(context).flatMap((s) =>
      s.groups.filter((g) => g.id !== "my-account").flatMap((g) => g.items.map((i) => i.route)),
    );
    expect(pages).toEqual(["/finance/savings"]);
    expect(routeAccess("/finance/savings", context)).toBe("open");
    expect(routeAccess("/class-savings/history", context)).not.toBe("open");
  });
});

const entitlements = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
vi.mock("@cendekia/api-client/entitlement", () => ({
  listUnitEntitlements: entitlements,
  listUnitFlags: async () => ({
    status: 200,
    data: { items: [{ key: "finance.test", enabled: false }] },
  }),
}));
vi.mock("@cendekia/api-client/access", () => ({
  getMyAccess: async () => ({
    status: 200,
    data: { unitId: "school", permissions: [{ key: "finance.handover.count", relation: "all" }] },
  }),
}));
it("keeps lapsed finance read-only and never mixes fallback with live grants", async () => {
  entitlements
    .mockResolvedValueOnce({
      status: 200,
      data: { items: [{ module: "finance", state: "read_only" }] },
    })
    .mockRejectedValueOnce(new Error("offline"));
  expect((await shellApi.getContext("school")).entitlements[0]?.state).toBe("read_only");
  expect(await shellApi.getContext("school")).toEqual(await shellApi.getContext(null));
});

it("uses effective flags, denies writes on lapsed Core and never falls back on read failure", async () => {
  entitlements
    .mockResolvedValueOnce({
      status: 200,
      data: { items: [{ module: "core", state: "read_only" }] },
    })
    .mockRejectedValueOnce(new Error("offline"));
  const context = await authenticatedShell.getContext("school");
  expect(context.access.readOnly).toBe(true);
  expect(context.flags).toEqual([{ key: "finance.test", enabled: false }]);
  await expect(authenticatedShell.getContext("school")).rejects.toThrow("offline");
  await expect(authenticatedShell.getContext("other")).rejects.toThrow("Access unavailable");
});

const identity = vi.hoisted(() => vi.fn<() => Promise<unknown>>());
const memberships = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
vi.mock("@cendekia/api-client/auth", () => ({ getMyAccount: identity }));
vi.mock("@cendekia/api-client/org", () => ({ listMyUnits: memberships }));

it("loads every membership of the verified board account before restoring the workspace", async () => {
  identity.mockResolvedValueOnce({
    status: 200,
    data: {
      account: { id: "board-id", kind: "board", status: "active" },
      linked: true,
      mfa: { required: true, verified: true },
    },
  });
  const row = (id: string) => ({
    unit: { id, name: id, level: "mi" },
    foundationName: "Foundation",
    roles: ["foundation_board"],
  });
  memberships
    .mockResolvedValueOnce({ status: 200, data: { items: [row("a")], nextCursor: "next" } })
    .mockResolvedValueOnce({ status: 200, data: { items: [row("b")] } });
  expect(await authenticatedShell.getWorkspace()).toMatchObject({
    accountId: "board-id",
    acrossUnits: true,
    foundation: "Foundation",
    units: [
      { id: "a", level: "MI" },
      { id: "b", level: "MI" },
    ],
  });
  expect(memberships).toHaveBeenLastCalledWith({ limit: 100, cursor: "next" });
});
