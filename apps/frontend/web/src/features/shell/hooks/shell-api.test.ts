import { ApiError } from "@cendekia/api-client";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { canAct } from "../model/lenses";
import { navigationFor } from "../model/navigation";
import { routeAccess } from "../model/route-access";
import { authenticatedShell, shellApi } from "./shell-api";

beforeEach(() => {
  vi.resetAllMocks();
});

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

  it.each([null, ""])(
    "grants zero entitlements and permissions when unit is %j",
    async (emptyUnit) => {
      const context = await shellApi.getContext(emptyUnit);
      expect(context).toEqual({
        entitlements: [],
        flags: [],
        access: { roles: [], readOnly: true, permissions: [] },
      });
      const pages = navigationFor(context).flatMap((s) =>
        s.groups.filter((g) => g.id !== "my-account").flatMap((g) => g.items.map((i) => i.route)),
      );
      expect(pages).toEqual([]);
      expect(routeAccess("/finance/savings", context)).toBe("module-not-active");
      expect(
        canAct("finance.deposit.create", "kelola", { access: context.access, state: "not_active" }),
      ).toBe(false);
    },
  );
});

const access = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
const entitlements = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
vi.mock("@cendekia/api-client/entitlement", () => ({
  listUnitEntitlements: entitlements,
  listUnitFlags: async () => ({
    status: 200,
    data: { items: [{ key: "finance.test", enabled: false }] },
  }),
}));
const admissions = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
vi.mock("@cendekia/api-client/admission", () => ({ getFoundationAdmissions: admissions }));
vi.mock("@cendekia/api-client/access", () => ({
  getMyAccess: access,
}));
const overview = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
const governance = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
const invoices = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
vi.mock("@cendekia/api-client/billing", () => ({ listFoundationInvoices: invoices }));
vi.mock("@cendekia/api-client/consolidation", () => ({
  getFoundationOverview: overview,
  getFoundationGovernance: governance,
}));

const schoolAccess = {
  status: 200,
  data: {
    unitId: "school",
    roles: [],
    readOnly: false,
    permissions: [{ key: "finance.handover.count", relation: "all" }],
  },
};

it("keeps lapsed finance read-only and fails closed when entitlements fail or return non-200", async () => {
  access.mockResolvedValue(schoolAccess);
  entitlements
    .mockResolvedValueOnce({
      status: 200,
      data: { items: [{ module: "finance", state: "read_only" }] },
    })
    .mockRejectedValueOnce(new Error("offline"))
    .mockResolvedValueOnce({ status: 500, data: { items: [] } })
    .mockResolvedValueOnce({ status: 501, data: { items: [] } })
    .mockResolvedValueOnce({ status: 403, data: { items: [] } });
  const ok = await shellApi.getContext("school");
  expect(ok.entitlements[0]?.state).toBe("read_only");
  expect(ok.access.permissions).toEqual([{ key: "finance.handover.count", relation: "all" }]);
  await expect(shellApi.getContext("school")).rejects.toThrow("offline");
  await expect(shellApi.getContext("school")).rejects.toThrow("Entitlements unavailable");
  await expect(shellApi.getContext("school")).rejects.toThrow("Entitlements unavailable");
  await expect(shellApi.getContext("school")).rejects.toThrow("Entitlements unavailable");
});

it("fails closed when getMyAccess returns 501, errors, or mismatches the unit", async () => {
  access
    .mockRejectedValueOnce(new ApiError(501, "Belum tersedia"))
    .mockResolvedValueOnce({ status: 501, data: { unitId: "school", permissions: [] } })
    .mockRejectedValueOnce(new TypeError("Failed to fetch"))
    .mockResolvedValueOnce({ status: 200, data: { unitId: "other", permissions: [] } });
  await expect(shellApi.getContext("school")).rejects.toMatchObject({ status: 501 });
  await expect(shellApi.getContext("school")).rejects.toThrow("Access unavailable");
  await expect(shellApi.getContext("school")).rejects.toThrow("Failed to fetch");
  await expect(shellApi.getContext("school")).rejects.toThrow("Access unavailable");
});

it("uses effective flags, denies writes on lapsed Core and never falls back on read failure", async () => {
  access.mockResolvedValue(schoolAccess);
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
      displayName: "Budi Bendahara",
      linked: true,
      mfa: { required: true, verified: true },
    },
  });
  memberships
    .mockResolvedValueOnce({ status: 200, data: { items: [row("a")], nextCursor: "next" } })
    .mockResolvedValueOnce({ status: 200, data: { items: [row("b")] } });
  expect(await authenticatedShell.getWorkspace()).toMatchObject({
    accountId: "board-id",
    person: "Budi Bendahara",
    acrossUnits: true,
    foundation: "Foundation",
    units: [
      { id: "a", level: "MI" },
      { id: "b", level: "MI" },
    ],
  });
  expect(memberships).toHaveBeenLastCalledWith({ limit: 100, cursor: "next" });
});

const row = (id: string) => ({
  unit: { id, name: id, level: "mi" },
  foundationName: "Foundation",
  roles: ["foundation_board"],
});

it("uses the teller's actual grants to show deposits and omit day closing", async () => {
  access.mockResolvedValueOnce({
    status: 200,
    data: {
      unitId: "school",
      roles: ["teller"],
      readOnly: false,
      permissions: [{ key: "finance.deposit.create", relation: "all" }],
    },
  });
  entitlements.mockResolvedValueOnce({
    status: 200,
    data: {
      items: [
        { module: "core", state: "active" },
        { module: "finance", state: "active" },
        { module: "attendance", state: "not_active" },
      ],
    },
  });
  const context = await shellApi.getContext("school");
  const routes = navigationFor(context).flatMap((system) =>
    system.groups.flatMap((group) => group.items.map((item) => item.route)),
  );
  expect(access).toHaveBeenCalledWith({ headers: { "X-Unit-ID": "school" } });
  expect(routes).toContain("/finance/savings");
  expect(routes).not.toContain("/savings/closing");
  expect(
    canAct("finance.day_close.lock", "kelola", { access: context.access, state: "active" }),
  ).toBe(false);
  expect(
    canAct("finance.deposit.create", "kelola", { access: context.access, state: "active" }),
  ).toBe(true);
});

it("opens the pages of Yayasan once a school is in the overview, and never for writing", async () => {
  access.mockResolvedValue({
    status: 200,
    data: {
      unitId: "a",
      roles: ["foundation_board"],
      readOnly: false,
      permissions: [
        { key: "consolidation.overview.read", relation: "all" },
        { key: "consolidation.policies.read", relation: "all" },
        { key: "admission.central.read", relation: "all" },
        { key: "billing.subscription_invoice.read", relation: "all" },
      ],
    },
  });
  const pages = async () => {
    const context = await shellApi.getFoundationContext!("f", "a");
    expect(context.access.readOnly).toBe(true);
    return navigationFor({ ...context, office: true }).flatMap((system) =>
      system.groups.flatMap((group) => group.items.map((item) => item.route)),
    );
  };
  invoices.mockRejectedValue(new ApiError(403, ""));
  admissions.mockRejectedValue(new ApiError(403, ""));
  governance.mockRejectedValueOnce(new ApiError(503, ""));
  overview.mockResolvedValueOnce({ status: 200, data: { units: [{ unitId: "a" }] } });
  expect(await pages()).toContain("/foundation-org/institutions");
  governance.mockResolvedValue({ status: 200, data: { policies: [], audits: [] } });
  overview.mockResolvedValue({ status: 200, data: { units: [{ unitId: "a" }] } });
  expect(await pages()).not.toContain("/foundation-org/policies");
  governance.mockResolvedValue({ status: 200, data: { policies: [{}], audits: [] } });
  expect(await pages()).toContain("/foundation-org/policies");
  expect(await pages()).not.toContain("/subscription/invoices");
  invoices.mockResolvedValue({ status: 200, data: { items: [{}] } });
  expect(await pages()).toContain("/subscription/invoices");
  expect(await pages()).not.toContain("/foundation-org/admissions");
  admissions.mockResolvedValue({ status: 200, data: { schools: [{ unitId: "a" }] } });
  expect(await pages()).toContain("/foundation-org/admissions");
  overview.mockResolvedValueOnce({ status: 200, data: { units: [] } });
  expect(await pages()).not.toContain("/foundation-org/institutions");
  overview.mockRejectedValueOnce(new ApiError(403, ""));
  expect(await pages()).not.toContain("/foundation-org/institutions");
  overview.mockRejectedValueOnce(new ApiError(503, ""));
  await expect(pages()).rejects.toMatchObject({ status: 503 });
});
