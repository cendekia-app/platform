import { configureApi } from "@cendekia/api-client";
import { afterEach, describe, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";

import { createDemoRepositories, startDemo } from "./repositories";
import { accountsOf, balanceOf } from "./savings";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

afterEach(() => configureApi({ getUnitId: () => null }));

describe("demo repositories", () => {
  it("exposes offline intent only for an opted-in synthetic store and an explicit savings unit", () => {
    const tenant = scenario.tenants[0]!;
    const store = createDemoStore(tenant);
    const unit = store.read().units.find((u) => u.modules.finance?.includes("savings"))!;
    const account = accountsOf(store.read(), unit.id)[0]!.id;
    const key = "10000000-0000-4000-8000-000000000001";
    const form = { lines: [{ accountId: account, amount: 10_000 }] };
    const entries = new Map<string, string>();
    const storage = {
      getItem: (name: string) => entries.get(name) ?? null,
      setItem: (name: string, bytes: string) => void entries.set(name, bytes),
      removeItem: (name: string) => void entries.delete(name),
    };
    const namespace = { scenario: "seed-a", actor: "opaque-demo-a" };
    const setup = { storage, namespace };
    const adapter = createDemoRepositories(store, undefined, undefined, setup);
    expect("offlineIntentsFor" in apiRepositories.savings).toBe(false);
    expect("offlineIntentsFor" in createDemoRepositories(store).savings).toBe(false);
    expect(adapter.savings.offlineIntentsFor?.("missing-unit")).toBeNull();
    expect(adapter.savings.offlineIntentsFor?.("")).toBeNull();
    const queue = adapter.savings.offlineIntentsFor?.(unit.id);
    expect(queue?.queue(key, form)).toBe(true);
    expect(store.read().deposits).toHaveLength(0);

    const fresh = createDemoStore(tenant);
    const reload = createDemoRepositories(fresh, undefined, undefined, setup);
    expect(reload.savings.offlineIntentsFor?.(unit.id)?.queued()).toEqual({ key, form });
    const otherActor = createDemoRepositories(fresh, undefined, undefined, {
      ...setup,
      namespace: { ...namespace, actor: "opaque-demo-b" },
    });
    expect(otherActor.savings.offlineIntentsFor?.(unit.id)?.queued()).toBeNull();
    expect(fresh.read().deposits).toHaveLength(0);
  });
  it("keeps demo unavailability explicit when the tab storage accessor denies access", async () => {
    const getter = vi.spyOn(window, "sessionStorage", "get").mockImplementation(() => {
      throw new Error("storage denied");
    });
    try {
      const adapter = startDemo(() => {});
      const workspace = await adapter.shell.getWorkspace();
      const statuses = workspace.units.map((unit) =>
        adapter.savings.offlineIntentsFor?.(unit.id)?.inspect(),
      );
      expect(statuses).toContain("unavailable");
      expect("offlineIntentsFor" in apiRepositories.savings).toBe(false);
    } finally {
      getter.mockRestore();
    }
  });

  it("records a deposit in the unit it was made for, whatever unit is active when it runs", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    const [tk, sd] = store.read().units;
    const account = accountsOf(store.read(), tk!.id)[0]!.id;
    const before = balanceOf(store.read(), account);
    configureApi({ getUnitId: () => sd!.id });

    await createDemoRepositories(store).savings.recordCollectiveDeposit(
      { lines: [{ accountId: account, amount: 5_000 }] },
      "key-1",
      tk!.id,
    );

    expect(balanceOf(store.read(), account)).toBe(before + 5_000);
  });
});
