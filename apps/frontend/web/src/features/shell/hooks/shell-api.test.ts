import { describe, expect, it, vi } from "vitest";

import { navigationFor } from "../model/navigation";
import { routeAccess } from "../model/route-access";
import { shellApi } from "./shell-api";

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
vi.mock("@cendekia/api-client/entitlement", () => ({ listUnitEntitlements: entitlements }));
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
